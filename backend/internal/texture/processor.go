// Package texture turns wallpaper photos into seamless local texture assets.
package texture

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"strings"

	"github.com/disintegration/imaging"
)

const (
	maxPhotoBytes     int64 = 12 << 20
	maxPhotoDimension       = 12000
	maxPhotoPixels    int64 = 24_000_000
	candidateSize           = 1024
	crossfadeBand           = 128
)

var (
	ErrInvalidPhoto      = errors.New("invalid wallpaper photo")
	ErrUnsupportedFormat = errors.New("photo must be JPEG or PNG")
	ErrAnimatedImage     = errors.New("animated images are not supported")
	ErrPhotoTooLarge     = errors.New("photo exceeds the 12 MiB limit")
	ErrPhotoCount        = errors.New("select exactly 3 or 4 photos")
	ErrQuality           = errors.New("no usable wallpaper photos")
)

// QualityError reports source quality failures that can be skipped when other
// photos in the same upload are usable.
type QualityError struct{ Reasons []string }

func (e *QualityError) Error() string {
	return "photo quality: " + strings.Join(e.Reasons, ", ")
}

type candidate struct {
	PNG           []byte
	SeamMismatch  float64
	GlareFraction float64
	Sharpness     float64
	score         float64
}

func processPhotos(paths []string) ([]candidate, error) {
	if len(paths) < 3 || len(paths) > 4 {
		return nil, ErrPhotoCount
	}
	processed := make([]candidate, 0, len(paths))
	for _, path := range paths {
		item, err := processPhoto(path)
		if err != nil {
			var quality *QualityError
			if errors.As(err, &quality) {
				continue
			}
			return nil, err
		}
		processed = append(processed, item)
	}
	if len(processed) == 0 {
		return nil, ErrQuality
	}
	return processed, nil
}

func processPhoto(path string) (candidate, error) {
	img, err := readOrientedImage(path)
	if err != nil {
		return candidate{}, err
	}

	cropped := imaging.CropCenter(img, min(img.Bounds().Dx(), img.Bounds().Dy()), min(img.Bounds().Dx(), img.Bounds().Dy()))
	resized := imaging.Resize(cropped, candidateSize, candidateSize, imaging.Lanczos)
	glare, sharpness := luminanceMetrics(resized)
	var qualityReasons []string
	if glare > 0.25 {
		qualityReasons = append(qualityReasons, "too much glare")
	}
	if sharpness < 5 {
		qualityReasons = append(qualityReasons, "image is too blurred")
	}
	if len(qualityReasons) > 0 {
		return candidate{}, &QualityError{Reasons: qualityReasons}
	}

	normalized := normalizeLighting(resized)
	mismatch := seamMismatch(normalized)
	tiled := crossfadeEdges(normalized)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, tiled); err != nil {
		return candidate{}, fmt.Errorf("encode texture PNG: %w", err)
	}
	return candidate{
		PNG:           encoded.Bytes(),
		SeamMismatch:  mismatch,
		GlareFraction: glare,
		Sharpness:     sharpness,
	}, nil
}

func readOrientedImage(path string) (*image.NRGBA, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPhoto, err)
	}
	if info.Size() > maxPhotoBytes {
		return nil, ErrPhotoTooLarge
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPhoto, err)
	}
	if isHEIC(file) {
		_ = file.Close()
		return nil, ErrUnsupportedFormat
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("%w: %v", ErrInvalidPhoto, err)
	}
	config, format, err := image.DecodeConfig(file)
	_ = file.Close()
	if err != nil {
		return nil, fmt.Errorf("%w: cannot decode image header", ErrInvalidPhoto)
	}
	if format != "jpeg" && format != "png" {
		return nil, ErrUnsupportedFormat
	}
	if format == "png" {
		animated, err := pngIsAnimated(path)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidPhoto, err)
		}
		if animated {
			return nil, ErrAnimatedImage
		}
	}
	pixels := int64(config.Width) * int64(config.Height)
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxPhotoDimension || config.Height > maxPhotoDimension || pixels > maxPhotoPixels {
		return nil, fmt.Errorf("%w: decoded dimensions exceed the limit", ErrInvalidPhoto)
	}

	decoded, err := imaging.Open(path, imaging.AutoOrientation(true))
	if err != nil {
		return nil, fmt.Errorf("%w: cannot decode image", ErrInvalidPhoto)
	}
	return imaging.Clone(decoded), nil
}

// isHEIC reports whether the file starts with an ISO-BMFF ftyp box, which
// covers HEIC/HEIF and other container formats Go's image decoders reject
// with a generic undecodable error. It consumes the file header; callers must
// seek back before decoding.
func isHEIC(file *os.File) bool {
	header := make([]byte, 12)
	if _, err := io.ReadFull(file, header); err != nil {
		return false
	}
	return string(header[4:8]) == "ftyp"
}

// pngIsAnimated reports whether the PNG carries an acTL animation-control
// chunk before its first IDAT chunk, which is how the APNG specification
// marks an animated image. Plain PNGs never contain acTL.
func pngIsAnimated(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	if _, err := file.Seek(8, io.SeekStart); err != nil {
		return false, err
	}
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(file, header); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return false, nil
			}
			return false, err
		}
		length := binary.BigEndian.Uint32(header[:4])
		switch string(header[4:8]) {
		case "acTL":
			return true, nil
		case "IDAT":
			return false, nil
		}
		if int64(length) > maxPhotoBytes {
			return false, nil
		}
		if _, err := file.Seek(int64(length)+4, io.SeekCurrent); err != nil {
			return false, err
		}
	}
}

func normalizeLighting(source *image.NRGBA) *image.NRGBA {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return imaging.Clone(source)
	}

	lum := make([]float64, width*height)
	var total float64
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			value := luminance(source.NRGBAAt(bounds.Min.X+x, bounds.Min.Y+y))
			lum[y*width+x] = value
			total += value
		}
	}
	mean := total / float64(width*height)
	if mean == 0 {
		return imaging.Clone(source)
	}

	stride := width + 1
	integral := make([]float64, (width+1)*(height+1))
	for y := 0; y < height; y++ {
		var row float64
		for x := 0; x < width; x++ {
			row += lum[y*width+x]
			integral[(y+1)*stride+x+1] = integral[y*stride+x+1] + row
		}
	}

	radius := max(1, min(width, height)/12)
	out := imaging.Clone(source)
	for y := 0; y < height; y++ {
		y0, y1 := max(0, y-radius), min(height, y+radius+1)
		for x := 0; x < width; x++ {
			x0, x1 := max(0, x-radius), min(width, x+radius+1)
			sum := integral[y1*stride+x1] - integral[y0*stride+x1] - integral[y1*stride+x0] + integral[y0*stride+x0]
			blurred := sum / float64((x1-x0)*(y1-y0))
			factor := 1.0
			if blurred >= 8 {
				factor = min(2, max(0.5, mean/blurred))
			}
			index := out.PixOffset(bounds.Min.X+x, bounds.Min.Y+y)
			for channel := 0; channel < 3; channel++ {
				out.Pix[index+channel] = uint8(math.Round(min(255, float64(out.Pix[index+channel])*factor)))
			}
		}
	}
	return out
}

func crossfadeEdges(source *image.NRGBA) *image.NRGBA {
	out := imaging.Clone(source)
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	horizontalBand := min(crossfadeBand, width/2)
	for y := 0; y < height; y++ {
		for i := 0; i < horizontalBand; i++ {
			t := bandRatio(i, horizontalBand)
			leftIndex := out.PixOffset(bounds.Min.X+i, bounds.Min.Y+y)
			rightIndex := out.PixOffset(bounds.Min.X+width-1-i, bounds.Min.Y+y)
			featherChannelPair(out, leftIndex, rightIndex, t)
		}
	}
	verticalBand := min(crossfadeBand, height/2)
	for x := 0; x < width; x++ {
		for i := 0; i < verticalBand; i++ {
			t := bandRatio(i, verticalBand)
			topIndex := out.PixOffset(bounds.Min.X+x, bounds.Min.Y+i)
			bottomIndex := out.PixOffset(bounds.Min.X+x, bounds.Min.Y+height-1-i)
			featherChannelPair(out, topIndex, bottomIndex, t)
		}
	}
	return out
}

func bandRatio(offset, band int) float64 {
	if band <= 1 {
		return 0
	}
	return float64(offset) / float64(band-1)
}

func featherChannelPair(img *image.NRGBA, first, second int, t float64) {
	for channel := 0; channel < 3; channel++ {
		a, b := float64(img.Pix[first+channel]), float64(img.Pix[second+channel])
		average := (a + b) / 2
		img.Pix[first+channel] = uint8(math.Round(average*(1-t) + a*t))
		img.Pix[second+channel] = uint8(math.Round(average*(1-t) + b*t))
	}
}

func luminanceMetrics(img *image.NRGBA) (glare float64, sharpness float64) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return 0, 0
	}
	lum := make([]float64, width*height)
	glarePixels := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			value := luminance(img.NRGBAAt(bounds.Min.X+x, bounds.Min.Y+y))
			lum[y*width+x] = value
			if value >= 250 {
				glarePixels++
			}
		}
	}
	glare = float64(glarePixels) / float64(width*height)
	if width < 3 || height < 3 {
		return glare, 0
	}

	var sum, sumSquares float64
	for y := 1; y < height-1; y++ {
		for x := 1; x < width-1; x++ {
			lap := 4*lum[y*width+x] - lum[(y-1)*width+x] - lum[(y+1)*width+x] - lum[y*width+x-1] - lum[y*width+x+1]
			sum += lap
			sumSquares += lap * lap
		}
	}
	count := float64((width - 2) * (height - 2))
	mean := sum / count
	return glare, max(0, sumSquares/count-mean*mean)
}

func seamMismatch(img *image.NRGBA) float64 {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return 0
	}
	var difference float64
	for y := 0; y < height; y++ {
		left := img.NRGBAAt(bounds.Min.X, bounds.Min.Y+y)
		right := img.NRGBAAt(bounds.Min.X+width-1, bounds.Min.Y+y)
		difference += math.Abs(float64(left.R)-float64(right.R)) + math.Abs(float64(left.G)-float64(right.G)) + math.Abs(float64(left.B)-float64(right.B))
	}
	for x := 0; x < width; x++ {
		top := img.NRGBAAt(bounds.Min.X+x, bounds.Min.Y)
		bottom := img.NRGBAAt(bounds.Min.X+x, bounds.Min.Y+height-1)
		difference += math.Abs(float64(top.R)-float64(bottom.R)) + math.Abs(float64(top.G)-float64(bottom.G)) + math.Abs(float64(top.B)-float64(bottom.B))
	}
	return difference / (float64(3*(width+height)) * 255)
}

func luminance(c color.NRGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

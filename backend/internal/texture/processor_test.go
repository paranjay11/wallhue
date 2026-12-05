package texture

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessPhotoProducesDeterministicSeamless1024PNG(t *testing.T) {
	path := writeJPEG(t, "pattern.jpg", patternedImage(160, 100), 90)

	first, err := processPhoto(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := processPhoto(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.PNG, second.PNG) {
		t.Fatal("same source produced different PNG bytes")
	}

	img, err := png.Decode(bytes.NewReader(first.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 1024 || img.Bounds().Dy() != 1024 {
		t.Fatalf("dimensions = %v, want 1024x1024", img.Bounds())
	}
	assertOppositeEdgesEqual(t, img)
}

func TestProcessPhotoRejectsInvalidInputs(t *testing.T) {
	corrupt := filepath.Join(t.TempDir(), "corrupt.jpg")
	if err := os.WriteFile(corrupt, []byte("not a jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	gifPath := filepath.Join(t.TempDir(), "animation.gif")
	if err := os.WriteFile(gifPath, []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00"), 0o600); err != nil {
		t.Fatal(err)
	}
	oversized := filepath.Join(t.TempDir(), "oversized.jpg")
	if err := os.WriteFile(oversized, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(oversized, maxPhotoBytes+1); err != nil {
		t.Fatal(err)
	}
	tooWide := writePNG(t, "wide.png", image.NewGray(image.Rect(0, 0, 12001, 1)))
	tooManyPixels := writeJPEG(t, "pixels.jpg", image.NewGray(image.Rect(0, 0, 5000, 5000)), 30)

	for _, test := range []struct {
		name string
		path string
		want error
	}{
		{name: "corrupt", path: corrupt, want: ErrInvalidPhoto},
		{name: "unsupported", path: gifPath, want: ErrUnsupportedFormat},
		{name: "compressed limit", path: oversized, want: ErrPhotoTooLarge},
		{name: "side limit", path: tooWide, want: ErrInvalidPhoto},
		{name: "decoded pixel limit", path: tooManyPixels, want: ErrInvalidPhoto},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := processPhoto(test.path); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestProcessPhotoRejectsBlurAndGlare(t *testing.T) {
	for _, test := range []struct {
		name string
		img  image.Image
	}{
		{name: "flat", img: uniformImage(64, 64, color.NRGBA{R: 80, G: 70, B: 60, A: 255})},
		{name: "glare", img: uniformImage(64, 64, color.NRGBA{R: 255, G: 255, B: 255, A: 255})},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := writePNG(t, test.name+".png", test.img)
			_, err := processPhoto(path)
			var quality *QualityError
			if !errors.As(err, &quality) {
				t.Fatalf("error = %v, want QualityError", err)
			}
		})
	}
}

func TestProcessPhotoRejectsAnimatedPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "animation.png")
	if err := os.WriteFile(path, animatedPNGBytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := processPhoto(path); !errors.Is(err, ErrAnimatedImage) {
		t.Fatalf("error = %v, want %v", err, ErrAnimatedImage)
	}
}

func TestProcessPhotoRejectsHEIC(t *testing.T) {
	heic := make([]byte, 24)
	binary.BigEndian.PutUint32(heic[0:4], uint32(len(heic)))
	copy(heic[4:8], "ftyp")
	copy(heic[8:12], "heic")
	path := filepath.Join(t.TempDir(), "photo.heic")
	if err := os.WriteFile(path, heic, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := processPhoto(path); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("error = %v, want %v", err, ErrUnsupportedFormat)
	}
}

// animatedPNGBytes builds a minimal valid PNG that carries the APNG acTL
// chunk before its first IDAT, which is how animated PNGs identify themselves.
func animatedPNGBytes() []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 1)
	binary.BigEndian.PutUint32(ihdr[4:8], 1)
	ihdr[8], ihdr[9] = 8, 2
	actl := make([]byte, 8)
	binary.BigEndian.PutUint32(actl[0:4], 1)
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	zw.Write([]byte{0, 255, 0, 0})
	zw.Close()
	var out bytes.Buffer
	out.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	out.Write(pngChunk("IHDR", ihdr))
	out.Write(pngChunk("acTL", actl))
	out.Write(pngChunk("IDAT", compressed.Bytes()))
	out.Write(pngChunk("IEND", nil))
	return out.Bytes()
}

func pngChunk(chunkType string, data []byte) []byte {
	var head bytes.Buffer
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(data)))
	head.Write(length[:])
	head.WriteString(chunkType)
	head.Write(data)
	var crc [4]byte
	binary.BigEndian.PutUint32(crc[:], crc32.ChecksumIEEE(head.Bytes()[4:]))
	head.Write(crc[:])
	return head.Bytes()
}

func TestProcessPhotosRequiresThreeOrFourSources(t *testing.T) {
	if _, err := processPhotos(nil); !errors.Is(err, ErrPhotoCount) {
		t.Fatalf("error = %v, want ErrPhotoCount", err)
	}
	if _, err := processPhotos(make([]string, 5)); !errors.Is(err, ErrPhotoCount) {
		t.Fatalf("error = %v, want ErrPhotoCount", err)
	}
}

func TestReadOrientedImageAppliesEXIFRotation(t *testing.T) {
	path := writeJPEG(t, "oriented.jpg", uniformImage(2, 1, color.NRGBA{R: 40, G: 50, B: 60, A: 255}), 90)
	addEXIFOrientation(t, path, 6)

	img, err := readOrientedImage(path)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 1 || img.Bounds().Dy() != 2 {
		t.Fatalf("oriented dimensions = %v, want 1x2", img.Bounds())
	}
}

func TestNormalizeLightingReducesBroadGradient(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			v := uint8(45 + 150*x/255)
			img.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	corrected := normalizeLighting(img)
	before := averageLuminance(img)
	after := averageLuminance(corrected)
	if after.Max-after.Min >= before.Max-before.Min {
		t.Fatalf("lighting range did not shrink: before %+v, after %+v", before, after)
	}
}

func TestLuminanceMetrics(t *testing.T) {
	flat := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range flat.Pix {
		flat.Pix[i] = 255
	}
	glare, sharpness := luminanceMetrics(flat)
	if glare != 1 || sharpness != 0 {
		t.Fatalf("flat white metrics = glare %v, sharpness %v", glare, sharpness)
	}

	_, patternedSharpness := luminanceMetrics(patternedImage(64, 64))
	if patternedSharpness < 5 {
		t.Fatalf("pattern sharpness = %v, want at least 5", patternedSharpness)
	}
}

type luminanceRange struct{ Min, Max float64 }

func averageLuminance(img *image.NRGBA) luminanceRange {
	bounds := img.Bounds()
	result := luminanceRange{Min: 255}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := luminance(img.NRGBAAt(x, y))
			result.Min = min(result.Min, value)
			result.Max = max(result.Max, value)
		}
	}
	return result
}

func assertOppositeEdgesEqual(t *testing.T, img image.Image) {
	t.Helper()
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		lr, lg, lb, _ := img.At(bounds.Min.X, y).RGBA()
		rr, rg, rb, _ := img.At(bounds.Max.X-1, y).RGBA()
		if lr != rr || lg != rg || lb != rb {
			t.Fatalf("horizontal edge mismatch at y=%d", y)
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		tr, tg, tb, _ := img.At(x, bounds.Min.Y).RGBA()
		br, bg, bb, _ := img.At(x, bounds.Max.Y-1).RGBA()
		if tr != br || tg != bg || tb != bb {
			t.Fatalf("vertical edge mismatch at x=%d", x)
		}
	}
}

func patternedImage(width, height int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			base := uint8(35 + 70*x/max(1, width-1))
			if (x+y)%2 == 0 {
				base += 120
			}
			img.SetNRGBA(x, y, color.NRGBA{R: base, G: base + 10, B: base + 20, A: 255})
		}
	}
	return img
}

func uniformImage(width, height int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func writePNG(t *testing.T, name string, img image.Image) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeJPEG(t *testing.T, name string, img image.Image, quality int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func addEXIFOrientation(t *testing.T, path string, orientation uint16) {
	t.Helper()
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	exif := new(bytes.Buffer)
	exif.WriteString("Exif\x00\x00")
	exif.Write([]byte{'I', 'I', 42, 0})
	_ = binary.Write(exif, binary.LittleEndian, uint32(8))
	_ = binary.Write(exif, binary.LittleEndian, uint16(1))
	_ = binary.Write(exif, binary.LittleEndian, uint16(0x0112))
	_ = binary.Write(exif, binary.LittleEndian, uint16(3))
	_ = binary.Write(exif, binary.LittleEndian, uint32(1))
	_ = binary.Write(exif, binary.LittleEndian, orientation)
	_ = binary.Write(exif, binary.LittleEndian, uint32(0))
	segmentLength := exif.Len() + 2
	segment := []byte{0xff, 0xe1, byte(segmentLength >> 8), byte(segmentLength)}
	segment = append(segment, exif.Bytes()...)
	if len(original) < 2 || original[0] != 0xff || original[1] != 0xd8 {
		t.Fatal("test fixture is not a JPEG")
	}
	updated := append([]byte{}, original[:2]...)
	updated = append(updated, segment...)
	updated = append(updated, original[2:]...)
	if err := os.WriteFile(path, updated, 0o600); err != nil {
		t.Fatal(err)
	}
}

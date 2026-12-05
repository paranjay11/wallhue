package api

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wallhue/backend/internal/catalog"
	"wallhue/backend/internal/texture"
)

func TestTextureEndpoints(t *testing.T) {
	h, svc := newTextureTestServer(t)
	before := stagingDirs(t, svc)
	body, contentType := textureMultipart(t, 3, validTexturePNG(t))
	req := httptest.NewRequest(http.MethodPost, "http://wallhue.test/api/v1/textures", body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-WallHue-Client", "1")
	req.Header.Set("Origin", "http://wallhue.test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201; body = %s", rec.Code, rec.Body.String())
	}
	var batch texture.Batch
	if err := json.Unmarshal(rec.Body.Bytes(), &batch); err != nil {
		t.Fatal(err)
	}
	if len(batch.Items) != 3 || batch.RecommendedID != batch.Items[0].ID {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	if after := stagingDirs(t, svc); !equalStrings(before, after) {
		t.Fatalf("staging directories leaked: before %v, after %v", before, after)
	}

	rec = get(t, h, "/api/v1/textures")
	var listed []texture.Item
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || len(listed) != 3 {
		t.Fatalf("list status/items = %d/%d", rec.Code, len(listed))
	}

	id := batch.RecommendedID
	rec = get(t, h, "/api/v1/textures/"+id)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d", rec.Code)
	}
	rec = get(t, h, "/api/v1/textures/"+id+"/tile")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("tile status/type = %d/%q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("tile response is not PNG")
	}

	req = httptest.NewRequest(http.MethodDelete, "http://wallhue.test/api/v1/textures/"+id, nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", rec.Code)
	}
	rec = get(t, h, "/api/v1/textures/"+id)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete = %d", rec.Code)
	}
	rec = get(t, h, "/api/v1/textures/"+id+"/tile")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("tile after delete = %d", rec.Code)
	}
}

func TestTextureUploadRequestProtection(t *testing.T) {
	for _, test := range []struct {
		name        string
		client      string
		contentType string
		origin      string
		want        int
	}{
		{name: "missing client", contentType: "multipart/form-data; boundary=wallhue", want: http.StatusForbidden},
		{name: "JSON instead of multipart", client: "1", contentType: "application/json", want: http.StatusUnsupportedMediaType},
		{name: "multipart without boundary", client: "1", contentType: "multipart/form-data", want: http.StatusUnsupportedMediaType},
		{name: "cross-site", client: "1", contentType: "multipart/form-data; boundary=wallhue", origin: "http://attacker.example", want: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, _ := newTextureTestServer(t)
			req := httptest.NewRequest(http.MethodPost, "http://wallhue.test/api/v1/textures", strings.NewReader("x"))
			req.Header.Set("Content-Type", test.contentType)
			if test.client != "" {
				req.Header.Set("X-WallHue-Client", test.client)
			}
			if test.origin != "" {
				req.Header.Set("Origin", test.origin)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d", rec.Code, test.want)
			}
		})
	}
}

func TestTextureUploadValidation(t *testing.T) {
	for _, test := range []struct {
		name  string
		count int
		photo []byte
		want  int
	}{
		{name: "wrong count", count: 2, photo: validTexturePNG(t), want: http.StatusBadRequest},
		{name: "corrupt", count: 3, photo: []byte("not an image"), want: http.StatusUnprocessableEntity},
		{name: "unsupported GIF", count: 3, photo: []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00"), want: http.StatusUnsupportedMediaType},
		{name: "animated PNG", count: 3, photo: animatedTexturePNG(), want: http.StatusUnsupportedMediaType},
		{name: "HEIC", count: 3, photo: heicBytes(), want: http.StatusUnsupportedMediaType},
		{name: "all poor quality", count: 3, photo: flatTexturePNG(t), want: http.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, svc := newTextureTestServer(t)
			body, contentType := textureMultipart(t, test.count, test.photo)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/textures", body)
			req.Header.Set("Content-Type", contentType)
			req.Header.Set("X-WallHue-Client", "1")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != test.want {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, test.want, rec.Body.String())
			}
			if len(svc.List()) != 0 {
				t.Fatal("failed upload persisted textures")
			}
		})
	}
}

func TestTextureUploadRejectsOversizedRequest(t *testing.T) {
	h, _ := newTextureTestServer(t)
	body := io.MultiReader(io.LimitReader(newlineReader{}, 50<<20+1), strings.NewReader("--wallhue\r\n"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/textures", body)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=wallhue")
	req.Header.Set("X-WallHue-Client", "1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestTextureUploadRejectsOversizedPhoto(t *testing.T) {
	h, _ := newTextureTestServer(t)
	header := "--wallhue\r\nContent-Disposition: form-data; name=\"photos\"; filename=\"large.png\"\r\nContent-Type: image/png\r\n\r\n"
	body := io.MultiReader(strings.NewReader(header), io.LimitReader(newlineReader{}, 12<<20+1))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/textures", body)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=wallhue")
	req.Header.Set("X-WallHue-Client", "1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", rec.Code)
	}
}

func TestTextureMalformedMultipartIsBadRequest(t *testing.T) {
	h, _ := newTextureTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/textures", strings.NewReader("not multipart"))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=wallhue")
	req.Header.Set("X-WallHue-Client", "1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestFreshTextureLibraryReturnsEmptyArray(t *testing.T) {
	h, _ := newTextureTestServer(t)
	rec := get(t, h, "/api/v1/textures")
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Fatalf("fresh library = %d %q, want 200 empty JSON array", rec.Code, rec.Body.String())
	}
}

func TestTextureUnknownIDIsNotFound(t *testing.T) {
	h, _ := newTextureTestServer(t)
	for _, path := range []string{"/api/v1/textures/missing", "/api/v1/textures/missing/tile"} {
		if rec := get(t, h, path); rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, rec.Code)
		}
	}
}

func newTextureTestServer(t *testing.T) (http.Handler, *texture.Service) {
	t.Helper()
	svc, err := texture.NewService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewServerWithTextures(catalog.NewService(catalog.NewMemoryStore()), svc), svc
}

func textureMultipart(t *testing.T, count int, photo []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	for i := 0; i < count; i++ {
		part, err := writer.CreateFormFile("photos", "photo.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(photo); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return body, writer.FormDataContentType()
}

func validTexturePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			base := uint8(35 + x)
			if (x+y)%2 == 0 {
				base += 120
			}
			img.SetNRGBA(x, y, color.NRGBA{R: base, G: base + 10, B: base + 20, A: 255})
		}
	}
	return encodeTexturePNG(t, img)
}

func flatTexturePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for i := range img.Pix {
		img.Pix[i] = 70
	}
	return encodeTexturePNG(t, img)
}

// animatedTexturePNG wraps the valid 64x64 fixture as an APNG by inserting the
// acTL animation-control chunk between IHDR and the first IDAT.
func animatedTexturePNG() []byte {
	return pngWithChunkAfterHeader("acTL", []byte{0, 0, 0, 1, 0, 0, 0, 0})
}

func heicBytes() []byte {
	heic := make([]byte, 24)
	binary.BigEndian.PutUint32(heic[0:4], uint32(len(heic)))
	copy(heic[4:8], "ftyp")
	copy(heic[8:12], "heic")
	return heic
}

func pngWithChunkAfterHeader(chunkType string, data []byte) []byte {
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		panic(err)
	}
	encoded := img.Bytes()
	chunk := pngChunkBytes(chunkType, data)
	out := make([]byte, 0, len(encoded)+len(chunk))
	out = append(out, encoded[:8+25]...) // signature + IHDR chunk
	out = append(out, chunk...)
	return append(out, encoded[8+25:]...)
}

func pngChunkBytes(chunkType string, data []byte) []byte {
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

func encodeTexturePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		t.Fatal(err)
	}
	return body.Bytes()
}

type newlineReader struct{}

func (newlineReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = '\n'
	}
	return len(p), nil
}

func stagingDirs(t *testing.T, svc *texture.Service) []string {
	t.Helper()
	probe, err := svc.NewStagingDirectory()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(probe)
	if err := os.Remove(probe); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(root, "upload-*"))
	if err != nil {
		t.Fatal(err)
	}
	return matches
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

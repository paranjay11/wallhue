package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServesFlutterIndexAtRoot(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://wallhue.test/", nil))

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.Code)
	}
	if !strings.Contains(res.Body.String(), "WallHue test shell") {
		t.Fatalf("body = %q, want Flutter index", res.Body.String())
	}
}

func TestServesStaticAsset(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://wallhue.test/main.dart.js", nil))

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.Code)
	}
	if got := res.Header().Get("Content-Type"); !strings.Contains(got, "javascript") {
		t.Fatalf("Content-Type = %q, want JavaScript", got)
	}
	if !strings.Contains(res.Body.String(), "console.log") {
		t.Fatalf("body = %q, want asset contents", res.Body.String())
	}
}

func TestClientRouteFallsBackToIndex(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://wallhue.test/products/p-sofa", nil))

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.Code)
	}
	if !strings.Contains(res.Body.String(), "WallHue test shell") {
		t.Fatalf("body = %q, want Flutter index", res.Body.String())
	}
}

func TestAPIRequestsAreNotReplacedByIndex(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://wallhue.test/api/v1/missing", nil))

	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want API 404", res.Code)
	}
	if got := res.Body.String(); got != "api missing\n" {
		t.Fatalf("body = %q, want API response", got)
	}
}

func TestRejectsWritesToStaticApp(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "http://wallhue.test/products", nil))

	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", res.Code)
	}
}

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "index.html"), "<!doctype html><title>WallHue test shell</title>")
	writeFile(t, filepath.Join(root, "main.dart.js"), "console.log('WallHue');")

	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
			return
		}
		http.Error(w, "api missing", http.StatusNotFound)
	})
	return NewHandler(api, root)
}

func writeFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

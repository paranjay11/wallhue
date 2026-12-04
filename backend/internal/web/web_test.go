package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalOnlyAllowsLoopbackAndPrivateLANAddresses(t *testing.T) {
	for _, host := range []string{
		"localhost:8080", "127.0.0.1:8080", "[::1]:8080",
		"192.168.1.25:8080", "10.0.0.2:8080", "172.16.0.2:8080", "[fd00::1]:8080",
	} {
		t.Run(host, func(t *testing.T) {
			called := false
			h := LocalOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			}))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://wallhue.test/health", nil)
			req.Host = host
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || !called {
				t.Fatalf("host %q: status = %d, called = %v", host, rec.Code, called)
			}
		})
	}
}

func TestLocalOnlyRejectsPublicAndRebindingHostnames(t *testing.T) {
	for _, host := range []string{"attacker.example:8080", "127.0.0.1.attacker.example", "8.8.8.8:8080"} {
		t.Run(host, func(t *testing.T) {
			called := false
			h := LocalOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			}))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "http://wallhue.test/health", nil)
			req.Host = host
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden || called {
				t.Fatalf("host %q: status = %d, called = %v", host, rec.Code, called)
			}
		})
	}
}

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

func TestMissingAssetReturnsNotFound(t *testing.T) {
	h := testHandler(t)

	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://wallhue.test/missing-hash.dart.js", nil))

	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", res.Code)
	}
	if strings.Contains(res.Body.String(), "WallHue test shell") {
		t.Fatal("missing asset returned the app index")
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

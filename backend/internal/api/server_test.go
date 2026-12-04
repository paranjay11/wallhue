package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"wallhue/backend/internal/catalog"
)

// newTestServer returns the API handler over a fresh seeded service.
func newTestServer() http.Handler {
	return NewServer(catalog.NewService(catalog.NewMemoryStore()))
}

// get performs a GET and returns the recorder.
func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := get(t, newTestServer(), "/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("expected status ok, got %s", body.Status)
	}
}

func TestListProducts_NoFilter(t *testing.T) {
	rec := get(t, newTestServer(), "/api/v1/products")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var page struct {
		Items []catalog.Product `json:"items"`
		Total int               `json:"total"`
		Limit int               `json:"limit"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if page.Total != 10 {
		t.Errorf("expected total 10, got %d", page.Total)
	}
	if page.Limit != 24 {
		t.Errorf("expected default limit 24, got %d", page.Limit)
	}
}

func TestListProducts_QueryFilters(t *testing.T) {
	h := newTestServer()

	// Kind filter.
	rec := get(t, h, "/api/v1/products?kind=texture")
	var page struct {
		Items []catalog.Product `json:"items"`
		Total int               `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if page.Total != 4 {
		t.Errorf("expected 4 textures, got %d", page.Total)
	}

	// Category filter by slug.
	rec = get(t, h, "/api/v1/products?category=living-room-furniture")
	page.Total = 0
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if page.Total != 2 {
		t.Errorf("expected 2 living room products, got %d", page.Total)
	}

	// Search.
	rec = get(t, h, "/api/v1/products?q=limewash")
	page.Total = 0
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if page.Total != 1 {
		t.Errorf("expected 1 limewash match, got %d", page.Total)
	}

	// Bad limit value.
	rec = get(t, h, "/api/v1/products?limit=abc")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for bad limit, got %d", rec.Code)
	}
}

func TestListProductsRejectsNonPositiveMaxPrice(t *testing.T) {
	for _, value := range []string{"0", "-1"} {
		rec := get(t, newTestServer(), "/api/v1/products?max_price="+value)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("max_price=%s: status = %d, want 400", value, rec.Code)
		}
	}
}

func TestGetProduct_FoundAndNotFound(t *testing.T) {
	h := newTestServer()

	rec := get(t, h, "/api/v1/products/p-sofa")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var p catalog.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if p.ID != "p-sofa" || len(p.Variants) != 2 {
		t.Errorf("unexpected product: %+v", p)
	}

	rec = get(t, h, "/api/v1/products/does-not-exist")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
	var errBody struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("bad error json: %v", err)
	}
	if errBody.Error.Message == "" {
		t.Error("expected non-empty error message")
	}
}

func TestSimilarProducts(t *testing.T) {
	rec := get(t, newTestServer(), "/api/v1/products/p-sofa/similar")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var similar []catalog.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &similar); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(similar) != 1 || similar[0].ID != "p-chair" {
		t.Errorf("expected p-chair, got %+v", similar)
	}
}

func TestCategoriesAndRooms(t *testing.T) {
	h := newTestServer()

	rec := get(t, h, "/api/v1/categories")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var cats []catalog.Category
	if err := json.Unmarshal(rec.Body.Bytes(), &cats); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(cats) != 3 {
		t.Errorf("expected 3 categories, got %d", len(cats))
	}

	rec = get(t, h, "/api/v1/rooms")
	var rooms []catalog.RoomScene
	if err := json.Unmarshal(rec.Body.Bytes(), &rooms); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(rooms) != 2 {
		t.Errorf("expected 2 rooms, got %d", len(rooms))
	}

	rec = get(t, h, "/api/v1/rooms/rs-living")
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	rec = get(t, h, "/api/v1/rooms/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestCatalogReadErrorsUseErrorShape(t *testing.T) {
	rec := get(t, newTestServer(), "/api/v1/products/nope")

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if _, ok := body["error"]; !ok {
		t.Fatal("expected an 'error' key in the response body")
	}
	_ = errors.New("keep errors import")
}

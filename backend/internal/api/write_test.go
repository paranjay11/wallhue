package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wallhue/backend/internal/catalog"
)

// post sends a JSON POST and returns the recorder.
func post(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	return rec
}

// patch sends a JSON PATCH.
func patch(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	return rec
}

func TestCollectionEndpoints(t *testing.T) {
	h := newTestServer()

	// Create.
	rec := post(t, h, "/api/v1/collections", map[string]string{"name": "Renovation picks"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var col catalog.Collection
	if err := json.Unmarshal(rec.Body.Bytes(), &col); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if col.Name != "Renovation picks" || col.ID == "" {
		t.Errorf("unexpected collection: %+v", col)
	}

	// Add an item.
	rec = post(t, h, "/api/v1/collections/"+col.ID+"/items", map[string]string{
		"product_id": "p-limewash", "variant_id": "v-limewash-linen",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &col); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(col.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(col.Items))
	}

	// Unknown variant is 404.
	rec = post(t, h, "/api/v1/collections/"+col.ID+"/items", map[string]string{
		"product_id": "p-limewash", "variant_id": "v-unknown",
	})
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}

	// List and get.
	rec = get(t, h, "/api/v1/collections")
	var cols []catalog.Collection
	if err := json.Unmarshal(rec.Body.Bytes(), &cols); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(cols) != 1 {
		t.Errorf("expected 1 collection, got %d", len(cols))
	}
	rec = get(t, h, "/api/v1/collections/"+col.ID)
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	rec = get(t, h, "/api/v1/collections/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}

	// Empty name is 400.
	rec = post(t, h, "/api/v1/collections", map[string]string{"name": ""})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty name, got %d", rec.Code)
	}

	// Malformed body is 400.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/collections", bytes.NewReader([]byte("{not json")))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for bad json, got %d", rec.Code)
	}
}

func TestRejectsCrossSiteAndNonJSONWrites(t *testing.T) {
	for _, test := range []struct {
		name        string
		path        string
		body        string
		contentType string
		origin      string
		fetchSite   string
		wantStatus  int
	}{
		{
			name: "cross-site origin", path: "/api/v1/collections", body: `{"name":"attack"}`,
			contentType: "application/json", origin: "http://attacker.example", wantStatus: http.StatusForbidden,
		},
		{
			name: "cross-site fetch metadata", path: "/api/v1/carts",
			contentType: "application/json", fetchSite: "cross-site", wantStatus: http.StatusForbidden,
		},
		{
			name: "non-JSON post", path: "/api/v1/carts",
			contentType: "text/plain", wantStatus: http.StatusUnsupportedMediaType,
		},
		{
			name: "same-origin JSON post", path: "/api/v1/collections", body: `{"name":"valid"}`,
			contentType: "application/json", origin: "http://wallhue.test", wantStatus: http.StatusCreated,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newTestServer()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "http://wallhue.test"+test.path, strings.NewReader(test.body))
			req.Header.Set("Content-Type", test.contentType)
			if test.origin != "" {
				req.Header.Set("Origin", test.origin)
			}
			if test.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", test.fetchSite)
			}
			h.ServeHTTP(rec, req)
			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, test.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestJSONBodiesAreLimitedAndContainOneDocument(t *testing.T) {
	h := newTestServer()
	oversize := `{"name":"` + strings.Repeat("a", 1<<20) + `"}`

	for _, test := range []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "too large", body: oversize, wantStatus: http.StatusRequestEntityTooLarge},
		{name: "trailing document", body: `{"name":"first"}{"name":"second"}`, wantStatus: http.StatusBadRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/collections", strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			h.ServeHTTP(rec, req)
			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, test.wantStatus)
			}
			if rec.Code == http.StatusCreated {
				t.Fatal("invalid request created a collection")
			}
		})
	}
}

func TestUpdateCartItemRequiresExplicitQuantity(t *testing.T) {
	h := newTestServer()
	rec := post(t, h, "/api/v1/carts", nil)
	var cart catalog.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatal(err)
	}
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/items", map[string]any{
		"product_id": "p-limewash", "variant_id": "v-limewash-linen", "quantity": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}

	for _, body := range []map[string]any{{}, {"quantity": nil}} {
		rec = patch(t, h, "/api/v1/carts/"+cart.ID+"/items/v-limewash-linen", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %v: expected 400, got %d", body, rec.Code)
		}
	}

	rec = get(t, h, "/api/v1/carts/"+cart.ID)
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatal(err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 1 {
		t.Fatalf("missing quantities changed cart: %+v", cart)
	}
}

func TestCartJourneyOverHTTP(t *testing.T) {
	h := newTestServer()

	// Create a cart.
	rec := post(t, h, "/api/v1/carts", nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var cart catalog.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if cart.ID == "" {
		t.Fatal("cart has no ID")
	}

	// Add an item.
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/items", map[string]any{
		"product_id": "p-limewash", "variant_id": "v-limewash-linen", "quantity": 2,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(cart.Items) != 1 || cart.TotalCents != 17800 {
		t.Errorf("unexpected cart: %+v", cart)
	}

	// Add a second product.
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/items", map[string]any{
		"product_id": "p-vase", "variant_id": "v-vase-terra", "quantity": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Update the first line's quantity.
	rec = patch(t, h, "/api/v1/carts/"+cart.ID+"/items/v-limewash-linen", map[string]any{"quantity": 1})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if cart.Items[0].Quantity != 1 {
		t.Errorf("expected quantity 1, got %d", cart.Items[0].Quantity)
	}

	// Out-of-stock variant is rejected.
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/items", map[string]any{
		"product_id": "p-chair", "variant_id": "v-chair-black", "quantity": 1,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 for out-of-stock, got %d", rec.Code)
	}

	// Zero quantity is 400.
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/items", map[string]any{
		"product_id": "p-vase", "variant_id": "v-vase-terra", "quantity": 0,
	})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for zero quantity, got %d", rec.Code)
	}

	// Remove the vase line.
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/carts/"+cart.ID+"/items/v-vase-terra", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(cart.Items) != 1 {
		t.Errorf("expected 1 line after removal, got %d", len(cart.Items))
	}

	// Checkout.
	rec = post(t, h, "/api/v1/carts/"+cart.ID+"/checkout", nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var order catalog.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if order.Status != "placed" || order.TotalCents != 8900 {
		t.Errorf("unexpected order: %+v", order)
	}

	// The order is fetchable.
	rec = get(t, h, "/api/v1/orders/"+order.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// The cart is empty after checkout.
	rec = get(t, h, "/api/v1/carts/"+cart.ID)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cart); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if len(cart.Items) != 0 {
		t.Errorf("expected empty cart after checkout, got %d items", len(cart.Items))
	}

	// Unknown cart is 404.
	rec = get(t, h, "/api/v1/carts/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

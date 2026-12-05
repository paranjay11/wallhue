// Package api exposes the catalog Service over HTTP using only the Go
// standard library. The ServeMux method+path patterns were introduced in
// Go 1.22.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"wallhue/backend/internal/catalog"
	"wallhue/backend/internal/texture"
)

// Server adapts the catalog service to HTTP handlers.
type Server struct {
	svc      *catalog.Service
	textures *texture.Service
}

// NewServer returns the catalog HTTP handler without a texture library.
func NewServer(svc *catalog.Service) http.Handler {
	return newServer(svc, nil)
}

// NewServerWithTextures returns the catalog and texture HTTP handler.
func NewServerWithTextures(svc *catalog.Service, textures *texture.Service) http.Handler {
	return newServer(svc, textures)
}

func newServer(svc *catalog.Service, textures *texture.Service) http.Handler {
	s := &Server{svc: svc, textures: textures}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/categories", s.handleCategories)
	mux.HandleFunc("GET /api/v1/products", s.handleListProducts)
	mux.HandleFunc("GET /api/v1/products/{id}", s.handleGetProduct)
	mux.HandleFunc("GET /api/v1/products/{id}/similar", s.handleSimilarProducts)
	mux.HandleFunc("GET /api/v1/rooms", s.handleListRooms)
	mux.HandleFunc("GET /api/v1/rooms/{id}", s.handleGetRoom)

	mux.HandleFunc("GET /api/v1/collections", s.handleListCollections)
	mux.HandleFunc("POST /api/v1/collections", s.handleCreateCollection)
	mux.HandleFunc("GET /api/v1/collections/{id}", s.handleGetCollection)
	mux.HandleFunc("POST /api/v1/collections/{id}/items", s.handleAddToCollection)

	mux.HandleFunc("POST /api/v1/carts", s.handleCreateCart)
	mux.HandleFunc("GET /api/v1/carts/{id}", s.handleGetCart)
	mux.HandleFunc("POST /api/v1/carts/{id}/items", s.handleAddToCart)
	mux.HandleFunc("PATCH /api/v1/carts/{id}/items/{variantId}", s.handleUpdateCartItem)
	mux.HandleFunc("DELETE /api/v1/carts/{id}/items/{variantId}", s.handleRemoveFromCart)
	mux.HandleFunc("POST /api/v1/carts/{id}/checkout", s.handleCheckout)
	mux.HandleFunc("GET /api/v1/orders/{id}", s.handleGetOrder)

	if s.textures != nil {
		mux.HandleFunc("POST /api/v1/textures", s.handleCreateTextures)
		mux.HandleFunc("GET /api/v1/textures", s.handleListTextures)
		mux.HandleFunc("GET /api/v1/textures/{id}", s.handleGetTexture)
		mux.HandleFunc("GET /api/v1/textures/{id}/tile", s.handleTextureTile)
		mux.HandleFunc("DELETE /api/v1/textures/{id}", s.handleDeleteTexture)
	}

	return guardWrites(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCategories(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.ListCategories())
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, err := parsePositiveInt(q.Get("limit"), catalog.DefaultLimit)
	if err != nil {
		writeError(w, http.StatusBadRequest, "limit must be an integer")
		return
	}
	offset, err := parseNonNegativeInt(q.Get("offset"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "offset must be an integer")
		return
	}
	maxPrice, err := parsePositiveInt64(q.Get("max_price"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "max_price must be an integer")
		return
	}

	page := s.svc.ListProducts(catalog.ProductFilter{
		CategorySlug:  q.Get("category"),
		Kind:          catalog.ProductKind(q.Get("kind")),
		Color:         q.Get("color"),
		Material:      q.Get("material"),
		Query:         q.Get("q"),
		MaxPriceCents: maxPrice,
		Sort:          q.Get("sort"),
		Limit:         limit,
		Offset:        offset,
	})
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetProduct(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleSimilarProducts(w http.ResponseWriter, r *http.Request) {
	similar, err := s.svc.SimilarProducts(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, similar)
}

func (s *Server) handleListRooms(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.ListRoomScenes())
}

func (s *Server) handleGetRoom(w http.ResponseWriter, r *http.Request) {
	room, err := s.svc.GetRoomScene(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "room not found")
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (s *Server) handleListCollections(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.ListCollections())
}

func (s *Server) handleCreateCollection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	col, err := s.svc.CreateCollection(req.Name)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, col)
}

func (s *Server) handleGetCollection(w http.ResponseWriter, r *http.Request) {
	col, err := s.svc.GetCollection(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "collection not found")
		return
	}
	writeJSON(w, http.StatusOK, col)
}

func (s *Server) handleAddToCollection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProductID string `json:"product_id"`
		VariantID string `json:"variant_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	col, err := s.svc.AddToCollection(r.PathValue("id"), req.ProductID, req.VariantID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, col)
}

func (s *Server) handleCreateCart(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusCreated, s.svc.CreateCart())
}

func (s *Server) handleGetCart(w http.ResponseWriter, r *http.Request) {
	cart, err := s.svc.GetCart(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "cart not found")
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (s *Server) handleAddToCart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProductID string `json:"product_id"`
		VariantID string `json:"variant_id"`
		Quantity  int    `json:"quantity"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	cart, err := s.svc.AddToCart(r.PathValue("id"), req.ProductID, req.VariantID, req.Quantity)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (s *Server) handleUpdateCartItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Quantity *int `json:"quantity"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if req.Quantity == nil {
		writeError(w, http.StatusBadRequest, "quantity is required")
		return
	}
	cart, err := s.svc.UpdateCartItem(r.PathValue("id"), r.PathValue("variantId"), *req.Quantity)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (s *Server) handleRemoveFromCart(w http.ResponseWriter, r *http.Request) {
	cart, err := s.svc.RemoveFromCart(r.PathValue("id"), r.PathValue("variantId"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (s *Server) handleCheckout(w http.ResponseWriter, r *http.Request) {
	order, err := s.svc.Checkout(r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	order, err := s.svc.GetOrder(r.PathValue("id"))
	if err != nil {
		writeNotFound(w, "order not found")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

// writeJSON sets the content type and writes the status and value.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes the API error convention: {"error":{"message":"..."}}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"message": msg},
	})
}

func writeNotFound(w http.ResponseWriter, msg string) {
	writeError(w, http.StatusNotFound, msg)
}

// writeStoreError maps service errors to status codes.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeNotFound(w, "not found")
	case errors.Is(err, catalog.ErrOutOfStock):
		writeError(w, http.StatusUnprocessableEntity, "variant out of stock or unknown")
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}

// guardWrites blocks cross-site browser mutations and requires JSON for
// POST/PATCH routes, which HTML forms and simple cross-origin requests cannot send.
func guardWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		origin := r.Header.Get("Origin")
		if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") || (origin != "" && !sameOrigin(r, origin)) {
			writeError(w, http.StatusForbidden, "cross-site writes are not allowed")
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/textures" {
			if r.Header.Get("X-WallHue-Client") != "1" {
				writeError(w, http.StatusForbidden, "WallHue client header is required")
				return
			}
			mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
				writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be multipart/form-data with a boundary")
				return
			}
		} else if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(r *http.Request, origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || !u.IsAbs() || u.Host != r.Host {
		return false
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return u.Scheme == scheme
}

const maxJSONBodyBytes = 64 << 10

// decodeJSON reads one size-limited JSON request body into v.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		writeError(w, http.StatusRequestEntityTooLarge, "JSON body is too large")
		return
	}
	writeError(w, http.StatusBadRequest, "invalid JSON body")
}

func parsePositiveInt(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, errors.New("invalid integer")
	}
	return n, nil
}

func parseNonNegativeInt(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, errors.New("invalid integer")
	}
	return n, nil
}

func parsePositiveInt64(raw string, fallback int64) (int64, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return 0, errors.New("invalid integer")
	}
	return n, nil
}

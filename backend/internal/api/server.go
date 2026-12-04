// Package api exposes the catalog Service over HTTP using only the Go
// standard library. The ServeMux method+path patterns were introduced in
// Go 1.22.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"wallhue/backend/internal/catalog"
)

// Server adapts the catalog service to HTTP handlers.
type Server struct {
	svc *catalog.Service
}

// NewServer returns the HTTP handler with all routes registered.
func NewServer(svc *catalog.Service) http.Handler {
	s := &Server{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/categories", s.handleCategories)
	mux.HandleFunc("GET /api/v1/products", s.handleListProducts)
	mux.HandleFunc("GET /api/v1/products/{id}", s.handleGetProduct)
	mux.HandleFunc("GET /api/v1/products/{id}/similar", s.handleSimilarProducts)
	mux.HandleFunc("GET /api/v1/rooms", s.handleListRooms)
	mux.HandleFunc("GET /api/v1/rooms/{id}", s.handleGetRoom)

	return mux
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
	maxPrice, err := parseNonNegativeInt64(q.Get("max_price"), 0)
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

// decodeJSON reads a JSON request body into v.
func decodeJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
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

func parseNonNegativeInt64(raw string, fallback int64) (int64, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return 0, errors.New("invalid integer")
	}
	return n, nil
}

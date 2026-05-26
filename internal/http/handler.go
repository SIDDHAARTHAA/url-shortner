package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi"
	"github.com/siddhaarthaa/url-shortner/internal/domain"
)

type URLService interface {
	Create(ctx context.Context, originalURL string) (domain.URL, error)
	Resolve(ctx context.Context, shortCode string) (domain.URL, error)
}

type Handler struct {
	service URLService
}

func NewHandler(service URLService) *Handler {
	return &Handler{service: service}
}

type createURLRequest struct {
	URL string `json:"url"`
}

type createURLResponse struct {
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *Handler) CreateURL(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}

	if _, err := url.ParseRequestURI(req.URL); err != nil {
		http.Error(w, "url must be a valid absolute URL", http.StatusBadRequest)
		return
	}

	saved, err := h.service.Create(r.Context(), req.URL)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create short url: %v", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, createURLResponse{
		ShortCode: saved.ShortCode,
		OriginalURL: saved.OriginalURL,
		CreatedAt: saved.CreatedAt,
	})
}

func (h *Handler) ResolveURL(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		http.Error(w,"shortCode is required", http.StatusBadRequest)
		return
	}

	found, err := h.service.Resolve(r.Context(), shortCode)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to resolve short url: %v", err), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, found.OriginalURL, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(v)
}
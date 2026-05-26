package httpapi

import (
	"context"
	"encoding/json"
	"errors"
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

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *Handler) CreateURL(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}

	if _, err := url.ParseRequestURI(req.URL); err != nil {
		writeError(w, http.StatusBadRequest, "url must be a valid absolute URL")
		return
	}

	saved, err := h.service.Create(r.Context(), req.URL)
	if err != nil {
		if errors.Is(err, domain.ErrConflict) {
			writeError(w, http.StatusConflict, "short code collision, please retry")
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to create short url: %v", err))
		return
	}

	writeJSON(w, http.StatusCreated, createURLResponse{
		ShortCode:   saved.ShortCode,
		OriginalURL: saved.OriginalURL,
		CreatedAt:   saved.CreatedAt,
	})
}

func (h *Handler) ResolveURL(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "shortCode is required")
		return
	}

	found, err := h.service.Resolve(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "short url not found")
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("failed to resolve short url: %v", err))
		return
	}

	http.Redirect(w, r, found.OriginalURL, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

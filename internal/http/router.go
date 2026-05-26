package httpapi

import (
	"net/http"

	"github.com/go-chi/chi"
)

func NewRouter(handler *Handler) http.Handler {
	r := chi.NewRouter()

	r.Post("/urls", handler.CreateURL)
	r.Get("/{shortCode}", handler.ResolveURL)

	return r
}
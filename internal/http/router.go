package httpapi

import (
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func NewRouter(handler *Handler, rateLimit func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Get("/healthz", handler.Health)

	if rateLimit != nil {
		r.With(rateLimit).Post("/urls", handler.CreateURL)
	} else {
		r.Post("/urls", handler.CreateURL)
	}

	r.Get("/{shortCode}", handler.ResolveURL)

	return r
}

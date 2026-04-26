package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/neenayal/RediSetGo/internal/api/handler"
)

func NewRouter(keysHandler *handler.KeysHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", handler.HealthCheck)
		r.Post("/keys", keysHandler.SetKey)
		r.Get("/keys/{key}", keysHandler.GetKey)
	})

	return r
}

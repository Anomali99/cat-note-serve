package routes

import (
	"github.com/go-chi/chi/v5"

	"cat-note-serve/internal/handler"
	"cat-note-serve/internal/middleware"
)

func RegisterTableRoutes(r chi.Router, tableHandler *handler.TableHandler, jwtSecret string) {
	r.Route("/tables", func(r chi.Router) {
		r.Use(middleware.JWTAuth(jwtSecret))

		r.Get("/", tableHandler.List)
		r.Post("/", tableHandler.Create)
		r.Get("/{id}", tableHandler.GetByID)
		r.Put("/{id}", tableHandler.Update)
		r.Delete("/{id}", tableHandler.Delete)
	})
}

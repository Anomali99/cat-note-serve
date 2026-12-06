package routes

import (
	"github.com/go-chi/chi/v5"

	"cat-note-serve/internal/handler"
	"cat-note-serve/internal/middleware"
)

func RegisterAuthRoutes(r chi.Router, authHandler *handler.AuthHandler, jwtSecret string) {
	r.Route("/auth", func(r chi.Router) {
		// Public routes
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtSecret))
			r.Get("/me", authHandler.Me)
		})
	})
}

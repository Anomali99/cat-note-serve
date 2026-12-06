package routes

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"cat-note-serve/internal/handler"
)

type Handlers struct {
	Auth *handler.AuthHandler
	// Nanti tinggal tambahkan modul berikutnya di sini:
	// Menu *handler.MenuHandler
	// Table *handler.TableHandler
}

func SetupRouter(h Handlers, jwtSecret string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"message": "Cat-Note-Serve is running",
			})
		})

		RegisterAuthRoutes(r, h.Auth, jwtSecret)
	})

	return r
}

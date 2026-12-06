package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"cat-note-serve/internal/config"
	"cat-note-serve/internal/handler"
	"cat-note-serve/internal/repository"
	"cat-note-serve/internal/routes"
	"cat-note-serve/internal/service"
)

func main() {
	_ = godotenv.Load()

	port := getEnv("APP_PORT", "8080")
	dbPath := getEnv("DB_PATH", "data/catnote.db")
	jwtSecret := getEnv("JWT_SECRET", "default-secret-key")
	jwtHours, _ := strconv.Atoi(getEnv("JWT_EXPIRES_HOURS", "24"))

	db, err := config.InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Dependency Injection
	userRepo := repository.NewUserRepository(db)
	tableRepo := repository.NewTableRepository(db)

	authService := service.NewAuthService(userRepo, jwtSecret, jwtHours)
	tableService := service.NewTableService(tableRepo)

	authHandler := handler.NewAuthHandler(authService)
	tableHandler := handler.NewTableHandler(tableService)

	// Setup Modular Router
	r := routes.SetupRouter(routes.Handlers{
		Auth:  authHandler,
		Table: tableHandler,
	}, jwtSecret)

	log.Printf("Cat-Note-Serve running on http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

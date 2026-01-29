package main

import (
	"log"
	"net/http"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/db"
	"pdf_parser/api/internal/handlers"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	gormDB, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/auth/register", handlers.Register(gormDB))

	addr := ":8080"
	log.Printf("api listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

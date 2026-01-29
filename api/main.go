package main

import (
	"log"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/db"
	"pdf_parser/api/internal/handlers"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	gormDB, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	userRepo := repo.NewUserRepo(gormDB)
	pdfRepo := repo.NewPdfRepo(gormDB)

	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", handlers.Register(userRepo))
		auth.POST("/login", handlers.Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), handlers.Logout())

		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), handlers.Me())

		v1.POST("/pdfs/upload", middleware.RequireJWT(userRepo, cfg), handlers.Upload(cfg, pdfRepo))
	}

	addr := ":8080"
	log.Printf("api listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}

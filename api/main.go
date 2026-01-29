package main

import (
	"log"
	"os"
	"path/filepath"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/db"
	"pdf_parser/api/internal/handlers"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/parser"
	"pdf_parser/api/internal/pipeline"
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
	pageRepo := repo.NewPageRepo(gormDB)

	var p parser.Parser = parser.NewStub()
	if cfg.ParserScriptPath != "" {
		abs, err := filepath.Abs(cfg.ParserScriptPath)
		if err == nil {
			if _, err := os.Stat(abs); err == nil {
				p = parser.NewPython(cfg.ParserPython, abs)
			}
		}
	}
	pl := pipeline.New(cfg.DataRoot, pdfRepo, pageRepo, p)

	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", handlers.Register(userRepo))
		auth.POST("/login", handlers.Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), handlers.Logout())

		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), handlers.Me())

		v1.POST("/pdfs/upload", middleware.RequireJWT(userRepo, cfg), handlers.Upload(cfg, pdfRepo, pl))
	}

	addr := ":8080"
	log.Printf("api listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}

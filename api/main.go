package main

import (
	"log"
	"os"
	"path/filepath"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/db"
	"pdf_parser/api/internal/events"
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

	// 這裡是註冊 pdf 轉圖片的 parser, 如果 cfg.ParserScriptPath 有設定，則使用 python 轉圖片，否則使用 stub。
	var p parser.Parser = parser.NewStub()
	if cfg.ParserScriptPath != "" {
		abs, err := filepath.Abs(cfg.ParserScriptPath)
		if err == nil {
			if _, err := os.Stat(abs); err == nil {
				p = parser.NewPython(cfg.ParserPython, abs)
			}
		}
	}
	// 註冊事件註冊，供 SSE 訂閱。
	reg := events.NewRegistry()
	// 註冊 pipeline，供上傳 PDF 使用。
	pl := pipeline.New(cfg.DataRoot, pdfRepo, pageRepo, p)
	// 註冊 registry，供 pipeline 使用。
	pl.SetRegistry(reg)

	router := gin.Default()
	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", handlers.Register(userRepo))
		auth.POST("/login", handlers.Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), handlers.Logout())

		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), handlers.Me())

		v1.POST("/pdfs/upload", middleware.RequireJWT(userRepo, cfg), handlers.Upload(cfg, pdfRepo, pl))
		v1.GET("/pdfs", middleware.RequireJWT(userRepo, cfg), handlers.ListPDFs(pdfRepo))
		v1.GET("/pdfs/:id", middleware.RequireJWT(userRepo, cfg), handlers.GetPDFDetail(pdfRepo, pageRepo))

		v1.GET("/jobs/:job_id/events", middleware.RequireJWT(userRepo, cfg), handlers.JobEventsSSE(pdfRepo, reg))
		v1.GET("/pdfs/:pdf_id/events", middleware.RequireJWT(userRepo, cfg), handlers.JobEventsSSE(pdfRepo, reg))

		v1.GET("/files/:user_id/:pdf_id/:filename", middleware.RequireJWT(userRepo, cfg), handlers.ServeFile(cfg))
	}

	addr := ":8080"
	log.Printf("api listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}

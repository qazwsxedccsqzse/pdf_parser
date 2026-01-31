package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/db"
	"pdf_parser/api/internal/embedder"
	"pdf_parser/api/internal/events"
	"pdf_parser/api/internal/handlers"
	"pdf_parser/api/internal/llm"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/parser"
	"pdf_parser/api/internal/pipeline"
	"pdf_parser/api/internal/repo"
)

func main() {
	// 從當前工作目錄載入 .env（可選；無檔案時沿用既有環境變數）
	_ = godotenv.Load()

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
	fmt.Println("[main] cfg.ParserScriptPath = ", cfg.ParserScriptPath)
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
	// 若設定 LLM / LLM_API 則啟用文字→向量並寫入 document_embeddings；否則傳 nil 跳過。
	var emb embedder.Embedder
	var embRepo repo.EmbeddingRepo
	var chatStreamer llm.ChatStreamer
	if cfg.LLMAPI != "" && cfg.LLM != "" {
		emb = embedder.NewOllama(cfg.LLMAPI, cfg.LLM)
		embRepo = repo.NewEmbeddingRepo(gormDB)
		chatStreamer = llm.NewOllamaChat(cfg.LLMAPI, "qwen3:0.6b")
	}
	// 註冊 pipeline，供上傳 PDF 使用。
	pl := pipeline.New(cfg.DataRoot, pdfRepo, pageRepo, p, emb, embRepo)
	// 註冊 registry，供 pipeline 使用。
	pl.SetRegistry(reg)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", handlers.Register(userRepo))
		auth.POST("/login", handlers.Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), handlers.Logout())

		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), handlers.Me())

		v1.POST("/chat", middleware.RequireJWT(userRepo, cfg), handlers.Chat(chatStreamer, cfg, emb, embRepo))

		v1.POST("/pdfs/upload", middleware.RequireJWT(userRepo, cfg), handlers.Upload(cfg, pdfRepo, pl))
		v1.GET("/pdfs", middleware.RequireJWT(userRepo, cfg), handlers.ListPDFs(pdfRepo))
		// 較長路徑先註冊，避免 /pdfs/:id 吃掉 /pdfs/:id/events；此處 :id 為 pdf_id (uuid)
		v1.GET("/pdfs/:id/events", middleware.RequireJWT(userRepo, cfg), handlers.JobEventsSSE(cfg, pdfRepo, reg))
		v1.GET("/pdfs/:id", middleware.RequireJWT(userRepo, cfg), handlers.GetPDFDetail(pdfRepo, pageRepo))

		v1.GET("/jobs/:job_id/events", middleware.RequireJWT(userRepo, cfg), handlers.JobEventsSSE(cfg, pdfRepo, reg))

		v1.GET("/files/:user_id/:pdf_id/:filename", handlers.ServeFile(cfg))
	}

	addr := ":8080"
	log.Printf("api listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}

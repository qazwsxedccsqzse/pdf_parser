package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testDBWithPDF(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.PDF{}, &models.Page{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func setupRouterWithUpload(dataRoot string, maxFileSizeMB int, userRepo repo.UserRepo, pdfRepo repo.PdfRepo, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	uploadCfg := &config.Config{
		JWTSecret:     cfg.JWTSecret,
		JWTExpiry:     cfg.JWTExpiry,
		DataRoot:      dataRoot,
		MaxFileSizeMB: maxFileSizeMB,
	}
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), Logout())
		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), Me())
		v1.POST("/pdfs/upload", middleware.RequireJWT(userRepo, cfg), Upload(uploadCfg, pdfRepo, nil))
	}
	return r
}

func TestUpload_Success(t *testing.T) {
	dir := t.TempDir()
	db := testDBWithPDF(t)
	cfg := testLoginConfig()
	cfg.DataRoot = dir
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	router := setupRouterWithUpload(dir, 0, userRepo, pdfRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, _ := w.CreateFormFile(UploadFormFileKey, "doc.pdf")
	part.Write([]byte("%PDF-1.4 fake content"))
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pdfs/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Errorf("status: got %d, want 202", rec.Code)
	}
	var res UploadResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.PdfID == "" || res.JobID == "" {
		t.Errorf("pdf_id and job_id must be non-empty: %+v", res)
	}
	if res.PdfID != res.JobID {
		t.Errorf("pdf_id and job_id should match for MVP: %+v", res)
	}

	var user models.User
	if err := db.Where("username = ?", "alice").First(&user).Error; err != nil {
		t.Fatalf("find user: %v", err)
	}
	destPath := filepath.Join(dir, fmt.Sprintf("%d", user.ID), res.PdfID, StoredPDFName)
	if _, err := os.Stat(destPath); err != nil {
		t.Errorf("file should exist at %s: %v", destPath, err)
	}
	var pdf models.PDF
	if err := db.Where("pdf_id = ?", res.PdfID).First(&pdf).Error; err != nil {
		t.Fatalf("find pdf: %v", err)
	}
	if pdf.Filename != "doc.pdf" || pdf.Status != models.PDFStatusPending || pdf.TotalPages != 0 {
		t.Errorf("pdf record: filename=%s status=%s total_pages=%d", pdf.Filename, pdf.Status, pdf.TotalPages)
	}
}

func TestUpload_NoToken_401(t *testing.T) {
	dir := t.TempDir()
	db := testDBWithPDF(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	router := setupRouterWithUpload(dir, 0, userRepo, pdfRepo, cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pdfs/upload", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestUpload_NoFile_400(t *testing.T) {
	dir := t.TempDir()
	db := testDBWithPDF(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	router := setupRouterWithUpload(dir, 0, userRepo, pdfRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	w.WriteField("other", "value")
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pdfs/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", rec.Code)
	}
}

func TestUpload_FileTooLarge_413(t *testing.T) {
	dir := t.TempDir()
	db := testDBWithPDF(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	router := setupRouterWithUpload(dir, 1, userRepo, pdfRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, _ := w.CreateFormFile(UploadFormFileKey, "big.pdf")
	big := make([]byte, 2*1024*1024)
	for i := range big {
		big[i] = 'x'
	}
	part.Write(big)
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/pdfs/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status: got %d, want 413", rec.Code)
	}
}

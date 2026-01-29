package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupRouterWithFiles(cfg *config.Config, userRepo repo.UserRepo) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), Logout())
		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), Me())
		v1.GET("/files/:user_id/:pdf_id/:filename", middleware.RequireJWT(userRepo, cfg), ServeFile(cfg))
	}
	return r
}

func testDBForFiles(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestServeFile_NoToken_401(t *testing.T) {
	dir := t.TempDir()
	cfg := testLoginConfig()
	cfg.DataRoot = dir
	db := testDBForFiles(t)
	userRepo := repo.NewUserRepo(db)
	router := setupRouterWithFiles(cfg, userRepo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files/1/pdf-uuid/page_1.png", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestServeFile_NotOwner_403(t *testing.T) {
	dir := t.TempDir()
	cfg := testLoginConfig()
	cfg.DataRoot = dir
	db := testDBForFiles(t)
	userRepo := repo.NewUserRepo(db)
	router := setupRouterWithFiles(cfg, userRepo)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	otherUserID := user.ID + 1

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files/"+strconv.FormatUint(uint64(otherUserID), 10)+"/pdf-uuid/page_1.png", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want 403", rec.Code)
	}
}

func TestServeFile_InvalidFilename_400(t *testing.T) {
	dir := t.TempDir()
	cfg := testLoginConfig()
	cfg.DataRoot = dir
	db := testDBForFiles(t)
	userRepo := repo.NewUserRepo(db)
	router := setupRouterWithFiles(cfg, userRepo)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	userIDStr := strconv.FormatUint(uint64(user.ID), 10)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files/"+userIDStr+"/pdf-uuid/x..y", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want 400", rec.Code)
	}
}

func TestServeFile_Success_200(t *testing.T) {
	dir := t.TempDir()
	cfg := testLoginConfig()
	cfg.DataRoot = dir
	db := testDBForFiles(t)
	userRepo := repo.NewUserRepo(db)
	router := setupRouterWithFiles(cfg, userRepo)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	userIDStr := strconv.FormatUint(uint64(user.ID), 10)
	pdfID := "pdf-123"
	subDir := filepath.Join(dir, userIDStr, pdfID)
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := []byte("image content")
	filePath := filepath.Join(subDir, "page_1.png")
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/files/"+userIDStr+"/"+pdfID+"/page_1.png", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	if rec.Body.String() != string(content) {
		t.Errorf("body: got %q, want %q", rec.Body.String(), string(content))
	}
}

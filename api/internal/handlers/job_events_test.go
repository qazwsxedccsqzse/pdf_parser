package handlers

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/events"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupRouterWithJobEvents(userRepo repo.UserRepo, pdfRepo repo.PdfRepo, reg *events.Registry, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), Logout())
		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), Me())
		v1.GET("/jobs/:job_id/events", middleware.RequireJWT(userRepo, cfg), JobEventsSSE(cfg, pdfRepo, reg))
		v1.GET("/pdfs/:id/events", middleware.RequireJWT(userRepo, cfg), JobEventsSSE(cfg, pdfRepo, reg))
	}
	return r
}

func testDBWithPDFForEvents(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.PDF{}, &models.Page{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestJobEvents_NoToken_401(t *testing.T) {
	db := testDBWithPDFForEvents(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	reg := events.NewRegistry()
	router := setupRouterWithJobEvents(userRepo, pdfRepo, reg, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/some-job-id/events", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestJobEvents_JobNotFound_404(t *testing.T) {
	db := testDBWithPDFForEvents(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	reg := events.NewRegistry()
	router := setupRouterWithJobEvents(userRepo, pdfRepo, reg, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/nonexistent-pdf-id/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", rec.Code)
	}
}

func TestJobEvents_NotOwner_403(t *testing.T) {
	db := testDBWithPDFForEvents(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	reg := events.NewRegistry()
	router := setupRouterWithJobEvents(userRepo, pdfRepo, reg, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	createActiveUser(t, db, "bob", "bob@example.com", "secret456")
	tokenAlice := loginAndGetToken(t, router, "alice", "secret123")

	var alice models.User
	db.Where("username = ?", "alice").First(&alice)
	var bob models.User
	db.Where("username = ?", "bob").First(&bob)
	pdf := models.PDF{UserID: bob.ID, PdfID: "bob-pdf-1", Filename: "bob.pdf", Status: models.PDFStatusPending}
	if err := pdfRepo.Create(&pdf); err != nil {
		t.Fatalf("create pdf: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/bob-pdf-1/events", nil)
	req.Header.Set("Authorization", "Bearer "+tokenAlice)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want 403", rec.Code)
	}
}

func TestJobEvents_Success_SSE_Stream(t *testing.T) {
	db := testDBWithPDFForEvents(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	reg := events.NewRegistry()
	router := setupRouterWithJobEvents(userRepo, pdfRepo, reg, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	pdf := models.PDF{UserID: user.ID, PdfID: "job-123", Filename: "doc.pdf", Status: models.PDFStatusProcessing}
	if err := pdfRepo.Create(&pdf); err != nil {
		t.Fatalf("create pdf: %v", err)
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		reg.Publish("job-123", events.JobEvent{
			Page: &events.PageEvent{Page: 1, ImagePath: "page_1.png", TextPath: "page_1.txt", Text: "hello"},
			Done: false,
		})
		time.Sleep(20 * time.Millisecond)
		reg.Publish("job-123", events.JobEvent{Done: true})
	}()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/job-123/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type: got %s, want text/event-stream", ct)
	}

	seenPage := false
	seenEnd := false
	scanner := bufio.NewScanner(rec.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event: page") {
			seenPage = true
		}
		if strings.HasPrefix(line, "event: end") {
			seenEnd = true
			break
		}
	}
	if err := scanner.Err(); err != nil {
		t.Logf("scan: %v", err)
	}
	if !seenPage {
		t.Error("expected to see event: page")
	}
	if !seenEnd {
		t.Error("expected to see event: end")
	}
}

func TestJobEvents_PdfID_Route(t *testing.T) {
	db := testDBWithPDFForEvents(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	reg := events.NewRegistry()
	router := setupRouterWithJobEvents(userRepo, pdfRepo, reg, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	pdf := models.PDF{UserID: user.ID, PdfID: "pdf-uuid-1", Filename: "f.pdf", Status: models.PDFStatusPending}
	if err := pdfRepo.Create(&pdf); err != nil {
		t.Fatalf("create pdf: %v", err)
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		reg.Publish("pdf-uuid-1", events.JobEvent{Done: true})
	}()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs/pdf-uuid-1/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
}

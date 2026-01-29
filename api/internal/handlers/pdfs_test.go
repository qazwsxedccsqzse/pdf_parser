package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func setupRouterWithPDFs(userRepo repo.UserRepo, pdfRepo repo.PdfRepo, pageRepo repo.PageRepo, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), Logout())
		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), Me())
		v1.GET("/pdfs", middleware.RequireJWT(userRepo, cfg), ListPDFs(pdfRepo))
		v1.GET("/pdfs/:id", middleware.RequireJWT(userRepo, cfg), GetPDFDetail(pdfRepo, pageRepo))
	}
	return r
}

func testDBWithPDFs(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.PDF{}, &models.Page{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestListPDFs_NoToken_401(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestListPDFs_Success_200(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	pdf1 := models.PDF{UserID: user.ID, PdfID: "uuid-1", Filename: "a.pdf", TotalPages: 2, Status: models.PDFStatusCompleted}
	if err := pdfRepo.Create(&pdf1); err != nil {
		t.Fatalf("create pdf: %v", err)
	}
	pdf2 := models.PDF{UserID: user.ID, PdfID: "uuid-2", Filename: "b.pdf", TotalPages: 1, Status: models.PDFStatusPending}
	if err := pdfRepo.Create(&pdf2); err != nil {
		t.Fatalf("create pdf: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	var body struct {
		Pdfs []ListPDFItem `json:"pdfs"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Pdfs) != 2 {
		t.Errorf("len(pdfs): got %d, want 2", len(body.Pdfs))
	}
	if body.Pdfs[0].Filename != "b.pdf" {
		t.Errorf("first pdf filename: got %s (expect DESC order)", body.Pdfs[0].Filename)
	}
	if body.Pdfs[1].Filename != "a.pdf" {
		t.Errorf("second pdf filename: got %s", body.Pdfs[1].Filename)
	}
}

func TestGetPDFDetail_NoToken_401(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs/1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestGetPDFDetail_NotFound_404(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs/99999", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status: got %d, want 404", rec.Code)
	}
}

func TestGetPDFDetail_NotOwner_403(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	createActiveUser(t, db, "bob", "bob@example.com", "secret456")
	tokenAlice := loginAndGetToken(t, router, "alice", "secret123")

	var bob models.User
	db.Where("username = ?", "bob").First(&bob)
	pdf := models.PDF{UserID: bob.ID, PdfID: "bob-pdf", Filename: "bob.pdf", TotalPages: 1, Status: models.PDFStatusCompleted}
	if err := pdfRepo.Create(&pdf); err != nil {
		t.Fatalf("create pdf: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs/"+strconv.FormatUint(uint64(pdf.ID), 10), nil)
	req.Header.Set("Authorization", "Bearer "+tokenAlice)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want 403", rec.Code)
	}
}

func TestGetPDFDetail_Success_200(t *testing.T) {
	db := testDBWithPDFs(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	pdfRepo := repo.NewPdfRepo(db)
	pageRepo := repo.NewPageRepo(db)
	router := setupRouterWithPDFs(userRepo, pdfRepo, pageRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	var user models.User
	db.Where("username = ?", "alice").First(&user)
	pdf := models.PDF{UserID: user.ID, PdfID: "detail-uuid", Filename: "detail.pdf", TotalPages: 2, Status: models.PDFStatusCompleted}
	if err := pdfRepo.Create(&pdf); err != nil {
		t.Fatalf("create pdf: %v", err)
	}
	page1 := models.Page{PdfID: pdf.ID, PageIndex: 1, ImagePath: "page_1.png", TextPath: "page_1.txt"}
	page2 := models.Page{PdfID: pdf.ID, PageIndex: 2, ImagePath: "page_2.png", TextPath: "page_2.txt"}
	if err := pageRepo.Create(&page1); err != nil {
		t.Fatalf("create page: %v", err)
	}
	if err := pageRepo.Create(&page2); err != nil {
		t.Fatalf("create page: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/pdfs/"+strconv.FormatUint(uint64(pdf.ID), 10), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	var body PDFDetailResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ID != pdf.ID || body.Filename != "detail.pdf" || body.TotalPages != 2 {
		t.Errorf("detail: id=%d filename=%s total_pages=%d", body.ID, body.Filename, body.TotalPages)
	}
	if len(body.ImageURLs) != 2 || len(body.TextURLs) != 2 {
		t.Errorf("image_urls len=%d text_urls len=%d", len(body.ImageURLs), len(body.TextURLs))
	}
	if body.ImageURLs[0] == "" || body.TextURLs[0] == "" {
		t.Error("image_urls and text_urls should be non-empty")
	}
}

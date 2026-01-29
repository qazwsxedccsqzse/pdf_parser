package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func setupRouter(userRepo repo.UserRepo) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
	}
	return r
}

func TestRegister_Success(t *testing.T) {
	db := testDB(t)
	router := setupRouter(repo.NewUserRepo(db))

	body := RegisterRequest{Username: "alice", Email: "alice@example.com", Password: "secret123"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status: got %d, want 201", rec.Code)
	}
	var res RegisterResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.ID == 0 {
		t.Error("response id should be non-zero")
	}

	var user models.User
	if err := db.First(&user, res.ID).Error; err != nil {
		t.Fatalf("find user: %v", err)
	}
	if user.Username != "alice" || user.Email != "alice@example.com" {
		t.Errorf("user: username=%s email=%s", user.Username, user.Email)
	}
	if user.State != models.UserStateInactive {
		t.Errorf("user state: got %d, want %d (inactive)", user.State, models.UserStateInactive)
	}
	if user.PasswordHash == "" || user.PasswordHash == "secret123" {
		t.Error("password must be hashed")
	}
}

func TestRegister_MissingFields_400(t *testing.T) {
	db := testDB(t)
	router := setupRouter(repo.NewUserRepo(db))

	tests := []struct {
		name string
		body RegisterRequest
	}{
		{"no username", RegisterRequest{Email: "a@b.com", Password: "x"}},
		{"no email", RegisterRequest{Username: "u", Password: "x"}},
		{"no password", RegisterRequest{Username: "u", Email: "a@b.com"}},
		{"all empty", RegisterRequest{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status: got %d, want 400", rec.Code)
			}
		})
	}
}

func TestRegister_DuplicateUsername_409(t *testing.T) {
	db := testDB(t)
	router := setupRouter(repo.NewUserRepo(db))

	body := RegisterRequest{Username: "bob", Email: "bob1@example.com", Password: "pass"}
	raw, _ := json.Marshal(body)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first register: got %d", rec1.Code)
	}

	body2 := RegisterRequest{Username: "bob", Email: "bob2@example.com", Password: "other"}
	raw2, _ := json.Marshal(body2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw2))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Errorf("duplicate username: got %d, want 409", rec2.Code)
	}
}

func TestRegister_DuplicateEmail_409(t *testing.T) {
	db := testDB(t)
	router := setupRouter(repo.NewUserRepo(db))

	body := RegisterRequest{Username: "u1", Email: "same@example.com", Password: "pass"}
	raw, _ := json.Marshal(body)
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("first register: got %d", rec1.Code)
	}

	body2 := RegisterRequest{Username: "u2", Email: "same@example.com", Password: "other"}
	raw2, _ := json.Marshal(body2)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(raw2))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Errorf("duplicate email: got %d, want 409", rec2.Code)
	}
}

// TestRegister_GetReturnsError：註冊端點只註冊 POST；Gin 對未註冊的 method 回傳 404（無匹配路由），非 405。
func TestRegister_GetReturnsError(t *testing.T) {
	db := testDB(t)
	router := setupRouter(repo.NewUserRepo(db))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/register", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET: got %d, want 404", rec.Code)
	}
}

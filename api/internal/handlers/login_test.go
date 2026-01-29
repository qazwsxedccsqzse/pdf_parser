package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func testDBForLogin(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func testLoginConfig() *config.Config {
	return &config.Config{
		JWTSecret: "test-secret-at-least-32-characters-long",
		JWTExpiry: 24 * time.Hour,
	}
}

func setupRouterWithLogin(userRepo repo.UserRepo, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
	}
	return r
}

func createActiveUser(t *testing.T, db *gorm.DB, username, email, password string) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	u := models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		State:        models.UserStateActive,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
}

func createInactiveUser(t *testing.T, db *gorm.DB, username, email, password string) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	u := models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		State:        models.UserStateInactive,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
}

func TestLogin_Success_ByUsername(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")

	body := LoginRequest{Username: "alice", Password: "secret123"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	var res LoginResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Token == "" {
		t.Error("token must be non-empty")
	}
}

func TestLogin_Success_ByEmail(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)
	createActiveUser(t, db, "bob", "bob@example.com", "pass456")

	body := LoginRequest{Email: "bob@example.com", Password: "pass456"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	var res LoginResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Token == "" {
		t.Error("token must be non-empty")
	}
}

func TestLogin_UserNotFound_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)

	body := LoginRequest{Username: "nobody", Password: "any"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestLogin_WrongPassword_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "correct")

	body := LoginRequest{Username: "alice", Password: "wrong"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestLogin_InactiveUser_403(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)
	createInactiveUser(t, db, "inactive", "inactive@example.com", "secret")

	body := LoginRequest{Username: "inactive", Password: "secret"}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want 403", rec.Code)
	}
	var out gin.H
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if msg, ok := out["error"].(string); !ok || msg != ErrAccountInactive {
		t.Errorf("error body: got %v, want message %q", out, ErrAccountInactive)
	}
}

func TestLogin_MissingFields_400(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)

	tests := []struct {
		name string
		body LoginRequest
	}{
		{"no password", LoginRequest{Username: "u", Email: "", Password: ""}},
		{"no identifier", LoginRequest{Username: "", Email: "", Password: "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status: got %d, want 400", rec.Code)
			}
		})
	}
}

func TestLogin_GetReturnsError(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithLogin(repo.NewUserRepo(db), cfg)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET: got %d, want 404", rec.Code)
	}
}

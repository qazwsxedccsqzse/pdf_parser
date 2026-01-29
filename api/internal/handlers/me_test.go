package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func setupRouterWithAuth(userRepo repo.UserRepo, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		auth.POST("/register", Register(userRepo))
		auth.POST("/login", Login(userRepo, cfg))
		auth.POST("/logout", middleware.RequireJWT(userRepo, cfg), Logout())
		v1.GET("/me", middleware.RequireJWT(userRepo, cfg), Me())
	}
	return r
}

func loginAndGetToken(t *testing.T, router *gin.Engine, username, password string) string {
	body := LoginRequest{Username: username, Password: password}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login: got %d", rec.Code)
	}
	var res LoginResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	return res.Token
}

func signJWT(t *testing.T, cfg *config.Config, userID uint, exp time.Time) string {
	claims := jwt.MapClaims{
		"sub": float64(userID),
		"iat": time.Now().Unix(),
		"exp": exp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}
	return signed
}

func TestMe_NoToken_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestMe_InvalidToken_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestMe_ExpiredToken_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	userRepo := repo.NewUserRepo(db)
	router := setupRouterWithAuth(userRepo, cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret")
	user, err := userRepo.FindByUsername("alice")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	expiredToken := signJWT(t, cfg, user.ID, time.Now().Add(-time.Hour))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+expiredToken)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestMe_InactiveUser_403(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)
	createInactiveUser(t, db, "inactive", "inactive@example.com", "secret")
	token := signJWT(t, cfg, 1, time.Now().Add(24*time.Hour))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want 403", rec.Code)
	}
}

func TestMe_Success_200(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
	var res MeResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if res.UserID == 0 {
		t.Error("user_id must be non-zero")
	}
}

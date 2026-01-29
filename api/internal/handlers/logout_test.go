package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pdf_parser/api/internal/repo"
)

func TestLogout_NoToken_401(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestLogout_Success(t *testing.T) {
	db := testDBForLogin(t)
	cfg := testLoginConfig()
	router := setupRouterWithAuth(repo.NewUserRepo(db), cfg)
	createActiveUser(t, db, "alice", "alice@example.com", "secret123")
	token := loginAndGetToken(t, router, "alice", "secret123")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", rec.Code)
	}
}

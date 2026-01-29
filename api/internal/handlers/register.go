package handlers

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"pdf_parser/api/internal/models"
)

const (
	bcryptCost = bcrypt.DefaultCost
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	ID uint `json:"id"`
}

func Register(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
			return
		}

		if req.Username == "" || req.Email == "" || req.Password == "" {
			respondJSON(w, http.StatusBadRequest, map[string]string{"error": "username, email and password are required"})
			return
		}

		var exists int64
		db.Model(&models.User{}).Where("username = ?", req.Username).Limit(1).Count(&exists)
		if exists > 0 {
			respondJSON(w, http.StatusConflict, map[string]string{"error": "username already taken"})
			return
		}
		db.Model(&models.User{}).Where("email = ?", req.Email).Limit(1).Count(&exists)
		if exists > 0 {
			respondJSON(w, http.StatusConflict, map[string]string{"error": "email already taken"})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
			return
		}

		user := models.User{
			Username:     req.Username,
			Email:        req.Email,
			PasswordHash: string(hash),
			State:        models.UserStateInactive,
		}
		if err := db.Create(&user).Error; err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(RegisterResponse{ID: user.ID})
	}
}

func respondJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

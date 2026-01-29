package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/middleware"
)

type MeResponse struct {
	UserID uint `json:"user_id"`
}

func Me() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get(middleware.UserIDKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		id, ok := userID.(uint)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
			return
		}
		c.JSON(http.StatusOK, MeResponse{UserID: id})
	}
}

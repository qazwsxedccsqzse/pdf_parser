package handlers

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/middleware"
)

// ServeFile 在驗證 JWT 且 user_id 與 path 一致後，從 DATA_ROOT/user_id/pdf_id/filename 提供檔案。
func ServeFile(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cfg.DataRoot == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DATA_ROOT not configured"})
			return
		}

		pathUserID := c.Param("user_id")
		pdfID := c.Param("pdf_id")
		filename := c.Param("filename")
		if pathUserID == "" || pdfID == "" || filename == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing user_id, pdf_id or filename"})
			return
		}

		if strings.Contains(filename, "..") || filepath.Clean(filename) != filename {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filename"})
			return
		}

		userIDVal, exists := c.Get(middleware.UserIDKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userID, ok := userIDVal.(uint)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
			return
		}

		expectedUserID := strconv.FormatUint(uint64(userID), 10)
		if pathUserID != expectedUserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "not owner of this resource"})
			return
		}

		dir := filepath.Join(cfg.DataRoot, pathUserID, pdfID)
		fullPath := filepath.Join(dir, filename)
		rel, err := filepath.Rel(dir, fullPath)
		if err != nil || strings.HasPrefix(rel, "..") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid path"})
			return
		}

		c.FileAttachment(fullPath, filename)
	}
}

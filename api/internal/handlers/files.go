package handlers

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/config"
)

// ServeFile 依 URL 參數 user_id、pdf_id、filename 從 DATA_ROOT/user_id/pdf_id/filename 提供檔案；不驗證 JWT。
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

package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/events"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"
)

// JobEventsSSE 回傳 SSE stream：每完成一頁推送 { page, image_url, text }，全部完成後送 end 並 close。
// image_url 為讀取磁碟檔案後轉成的 data URL；讀檔失敗時為空字串。
// 路由可為 GET /jobs/:job_id/events 或 GET /pdfs/:id/events（此處 :id 為 pdf_id uuid）。
func JobEventsSSE(cfg *config.Config, pdfRepo repo.PdfRepo, reg *events.Registry) gin.HandlerFunc {
	return func(c *gin.Context) {
		jobID := c.Param("job_id")
		if jobID == "" {
			jobID = c.Param("id") // GET /pdfs/:id/events
		}
		if jobID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing job_id or pdf id"})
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

		pdf, err := pdfRepo.GetByPdfID(jobID)
		if err != nil {
			if err == repo.ErrPdfNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load job"})
			return
		}
		if pdf.UserID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "not owner of this job"})
			return
		}

		ch, cancel := reg.Subscribe(jobID)
		defer cancel()

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Status(http.StatusOK)
		c.Writer.Flush()

		userIDStr := strconv.FormatUint(uint64(userID), 10)

		for ev := range ch {
			if ev.Done {
				_, _ = c.Writer.WriteString("event: end\ndata: {}\n\n")
				c.Writer.Flush()
				return
			}
			if ev.Page == nil {
				continue
			}
			imageURL := buildImageDataURL(cfg, userIDStr, jobID, ev.Page.ImagePath)
			payload := map[string]interface{}{
				"page":      ev.Page.Page,
				"image_url": imageURL,
				"text":      ev.Page.Text,
			}
			data, _ := json.Marshal(payload)
			_, _ = c.Writer.WriteString("event: page\ndata: " + string(data) + "\n\n")
			c.Writer.Flush()
		}
	}
}

func buildImageDataURL(cfg *config.Config, userIDStr, jobID, imagePath string) string {
	if cfg == nil || cfg.DataRoot == "" {
		return ""
	}
	filename := imagePath
	if strings.Contains(filename, "..") || filepath.Clean(filename) != filename {
		return ""
	}
	dir := filepath.Join(cfg.DataRoot, userIDStr, jobID)
	fullPath := filepath.Join(dir, filename)
	rel, err := filepath.Rel(dir, fullPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return ""
	}
	mimeType := mime.TypeByExtension(filepath.Ext(filename))
	if mimeType == "" {
		mimeType = "image/png"
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func schemeHost(r *http.Request) string {
	scheme := r.URL.Scheme
	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}
	host := r.Host
	if host == "" {
		host = r.URL.Host
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

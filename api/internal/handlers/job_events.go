package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/events"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"
)

// JobEventsSSE 回傳 SSE stream：每完成一頁推送 { page, image_url, text }，全部完成後送 end 並 close。
// 路由可為 GET /jobs/:job_id/events 或 GET /pdfs/:pdf_id/events，job_id 與 pdf_id 同義。
func JobEventsSSE(pdfRepo repo.PdfRepo, reg *events.Registry) gin.HandlerFunc {
	return func(c *gin.Context) {
		jobID := c.Param("job_id")
		if jobID == "" {
			jobID = c.Param("pdf_id")
		}
		if jobID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing job_id or pdf_id"})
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

		baseURL := schemeHost(c.Request)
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
			imageURL := baseURL + "/api/v1/files/" + userIDStr + "/" + jobID + "/" + ev.Page.ImagePath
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

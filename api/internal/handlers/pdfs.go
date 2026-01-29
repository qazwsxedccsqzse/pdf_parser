package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"
)

// ListPDFItem 列表單筆回應。
type ListPDFItem struct {
	ID         uint   `json:"id"`
	Filename   string `json:"filename"`
	TotalPages int    `json:"total_pages"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

// ListPDFs 回傳該用戶下所有 PDF 列表（RequireJWT）。
func ListPDFs(pdfRepo repo.PdfRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		list, err := pdfRepo.ListByUserID(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list pdfs"})
			return
		}

		items := make([]ListPDFItem, 0, len(list))
		for _, pdf := range list {
			items = append(items, ListPDFItem{
				ID:         pdf.ID,
				Filename:   pdf.Filename,
				TotalPages: pdf.TotalPages,
				Status:     pdf.Status,
				CreatedAt:  pdf.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			})
		}
		c.JSON(http.StatusOK, gin.H{"pdfs": items})
	}
}

// PDFDetailResponse 單一 PDF 詳情回應（含各頁 image_url、text_url，順序與頁序一致）。
type PDFDetailResponse struct {
	ID         uint     `json:"id"`
	Filename   string   `json:"filename"`
	TotalPages int      `json:"total_pages"`
	ImageURLs  []string `json:"image_urls"`
	TextURLs   []string `json:"text_urls"`
}

// GetPDFDetail 回傳單一 PDF 詳情；id 為 pdf 主鍵，須為該用戶擁有（RequireJWT）。
func GetPDFDetail(pdfRepo repo.PdfRepo, pageRepo repo.PageRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		idStr := c.Param("id")
		if idStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing id"})
			return
		}
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}

		pdf, err := pdfRepo.GetByID(uint(id))
		if err != nil {
			if err == repo.ErrPdfNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "pdf not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load pdf"})
			return
		}
		if pdf.UserID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "not owner of this pdf"})
			return
		}

		pages, err := pageRepo.ListByPdfID(pdf.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load pages"})
			return
		}

		baseURL := schemeHost(c.Request)
		userIDStr := strconv.FormatUint(uint64(userID), 10)
		imageURLs := make([]string, 0, len(pages))
		textURLs := make([]string, 0, len(pages))
		for _, p := range pages {
			imageURLs = append(imageURLs, baseURL+"/api/v1/files/"+userIDStr+"/"+pdf.PdfID+"/"+p.ImagePath)
			textURLs = append(textURLs, baseURL+"/api/v1/files/"+userIDStr+"/"+pdf.PdfID+"/"+p.TextPath)
		}

		c.JSON(http.StatusOK, PDFDetailResponse{
			ID:         pdf.ID,
			Filename:   pdf.Filename,
			TotalPages: pdf.TotalPages,
			ImageURLs:  imageURLs,
			TextURLs:   textURLs,
		})
	}
}

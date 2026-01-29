package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/pipeline"
	"pdf_parser/api/internal/repo"
)

const (
	UploadFormFileKey = "file"
	StoredPDFName     = "original.pdf"
)

type UploadResponse struct {
	PdfID string `json:"pdf_id"`
	JobID string `json:"job_id"`
}

func Upload(cfg *config.Config, pdfRepo repo.PdfRepo, pl *pipeline.Pipeline) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cfg.DataRoot == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DATA_ROOT not configured"})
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

		if cfg.MaxFileSizeMB > 0 && c.Request.ContentLength > 0 {
			maxBytes := int64(cfg.MaxFileSizeMB) * 1024 * 1024
			if c.Request.ContentLength > maxBytes {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large"})
				return
			}
		}

		file, header, err := c.Request.FormFile(UploadFormFileKey)
		if err != nil {
			if err == http.ErrMissingFile {
				c.JSON(http.StatusBadRequest, gin.H{"error": "missing file"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid form file"})
			return
		}
		defer file.Close()

		filename := header.Filename
		if filename == "" {
			filename = "document.pdf"
		}

		if cfg.MaxFileSizeMB > 0 && header.Size > int64(cfg.MaxFileSizeMB*1024*1024) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large"})
			return
		}

		pdfID := uuid.New().String()
		dir := filepath.Join(cfg.DataRoot, fmt.Sprintf("%d", userID), pdfID)
		if err := os.MkdirAll(dir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create directory"})
			return
		}

		destPath := filepath.Join(dir, StoredPDFName)
		dest, err := os.Create(destPath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
		defer dest.Close()

		maxBytes := int64(0)
		if cfg.MaxFileSizeMB > 0 {
			maxBytes = int64(cfg.MaxFileSizeMB) * 1024 * 1024
		}
		var n int64
		if maxBytes > 0 {
			n, err = io.Copy(dest, io.LimitReader(file, maxBytes+1))
		} else {
			n, err = io.Copy(dest, file)
		}
		if err != nil {
			os.Remove(destPath)
			os.Remove(dir)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
			return
		}
		if maxBytes > 0 && n > maxBytes {
			os.Remove(destPath)
			os.Remove(dir)
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large"})
			return
		}

		pdf := models.PDF{
			UserID:     userID,
			PdfID:      pdfID,
			Filename:   filename,
			TotalPages: 0,
			Status:     models.PDFStatusPending,
		}
		if err := pdfRepo.Create(&pdf); err != nil {
			os.Remove(destPath)
			os.Remove(dir)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create record"})
			return
		}

		if pl != nil {
			go pl.Process(pdfID)
		}

		c.JSON(http.StatusAccepted, UploadResponse{PdfID: pdfID, JobID: pdfID})
	}
}

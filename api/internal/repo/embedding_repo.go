package repo

import (
	"context"

	"pdf_parser/api/internal/models"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

// EmbeddingRepo 負責 document_embeddings 的持久化。
type EmbeddingRepo interface {
	CreatePageEmbedding(ctx context.Context, pdfID, pageID uint, embedding []float32) error
}

type embeddingRepo struct {
	db *gorm.DB
}

// NewEmbeddingRepo 建立 EmbeddingRepo。
func NewEmbeddingRepo(db *gorm.DB) EmbeddingRepo {
	return &embeddingRepo{db: db}
}

// CreatePageEmbedding 寫入一筆頁面文字向量。
func (r *embeddingRepo) CreatePageEmbedding(ctx context.Context, pdfID, pageID uint, embedding []float32) error {
	if len(embedding) == 0 {
		return nil
	}
	rec := models.DocumentEmbedding{
		PdfID:     pdfID,
		PageID:    &pageID,
		Embedding: pgvector.NewVector(embedding),
	}
	return r.db.WithContext(ctx).Create(&rec).Error
}

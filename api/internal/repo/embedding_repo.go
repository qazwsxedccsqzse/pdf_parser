package repo

import (
	"context"

	"pdf_parser/api/internal/models"

	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

// SearchResult 相似度搜尋單筆結果，供讀取頁面文字用。
type SearchResult struct {
	PdfID     string `gorm:"column:pdf_id"`
	Filename  string `gorm:"column:filename"`
	PageID    uint   `gorm:"column:page_id"`
	PageIndex int    `gorm:"column:page_index"`
	TextPath  string `gorm:"column:text_path"`
}

// EmbeddingRepo 負責 document_embeddings 的持久化與相似度搜尋。
type EmbeddingRepo interface {
	CreatePageEmbedding(ctx context.Context, pdfID, pageID uint, embedding []float32) error
	SearchSimilar(ctx context.Context, userID uint, queryVec []float32, limit int) ([]SearchResult, error)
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

// SearchSimilar 依 query 向量做 L2 最近鄰搜尋，僅限該使用者的 PDF，回傳 top limit 筆。
func (r *embeddingRepo) SearchSimilar(ctx context.Context, userID uint, queryVec []float32, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}
	vec := pgvector.NewVector(queryVec)
	var out []SearchResult
	err := r.db.WithContext(ctx).Raw(
		`SELECT pdfs.pdf_id AS pdf_id, pdfs.filename AS filename, p.id AS page_id, p.page_index AS page_index, p.text_path AS text_path
		 FROM document_embeddings de
		 JOIN pages p ON de.page_id = p.id
		 JOIN pdfs ON p.pdf_id = pdfs.id
		 WHERE pdfs.user_id = ?
		 ORDER BY de.embedding <-> ?
		 LIMIT ?`,
		userID, vec, limit,
	).Scan(&out).Error
	return out, err
}

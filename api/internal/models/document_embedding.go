package models

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

// DocumentEmbedding 存 PDF 與每頁文字的向量；page_id 為 NULL 時表示整份 PDF 的向量。
// Embedding 維度須與 EMBEDDING_DIMENSION / Ollama 模型一致（預設 768）。
type DocumentEmbedding struct {
	ID        uint            `gorm:"primaryKey"`
	PdfID     uint            `gorm:"not null;index:idx_doc_emb_pdf_id"`
	PageID    *uint           `gorm:"index:idx_doc_emb_page_id"`
	Embedding pgvector.Vector `gorm:"type:vector(768);not null"`
	CreatedAt time.Time       `gorm:"autoCreateTime"`
}

func (DocumentEmbedding) TableName() string {
	return "document_embeddings"
}

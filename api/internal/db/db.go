package db

import (
	"log"

	"pdf_parser/api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error; err != nil {
		log.Printf("CREATE EXTENSION vector: %v", err)
		return nil, err
	}
	if err := db.AutoMigrate(&models.User{}, &models.PDF{}, &models.Page{}, &models.DocumentEmbedding{}); err != nil {
		log.Printf("AutoMigrate: %v", err)
		return nil, err
	}
	// HNSW 索引利於之後相似度搜尋；若已存在則略過。
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_document_embeddings_embedding ON document_embeddings USING hnsw (embedding vector_l2_ops)").Error
	return db, nil
}

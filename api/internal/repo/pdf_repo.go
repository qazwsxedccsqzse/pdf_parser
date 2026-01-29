package repo

import (
	"pdf_parser/api/internal/models"

	"gorm.io/gorm"
)

type PdfRepo interface {
	Create(pdf *models.PDF) error
}

type pdfRepo struct {
	db *gorm.DB
}

func NewPdfRepo(db *gorm.DB) PdfRepo {
	return &pdfRepo{db: db}
}

func (r *pdfRepo) Create(pdf *models.PDF) error {
	return r.db.Create(pdf).Error
}

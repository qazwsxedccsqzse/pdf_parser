package repo

import (
	"pdf_parser/api/internal/models"

	"gorm.io/gorm"
)

type PageRepo interface {
	Create(page *models.Page) error
	ListByPdfID(pdfID uint) ([]*models.Page, error)
}

type pageRepo struct {
	db *gorm.DB
}

func NewPageRepo(db *gorm.DB) PageRepo {
	return &pageRepo{db: db}
}

func (r *pageRepo) Create(page *models.Page) error {
	return r.db.Create(page).Error
}

func (r *pageRepo) ListByPdfID(pdfID uint) ([]*models.Page, error) {
	var list []*models.Page
	err := r.db.Where("pdf_id = ?", pdfID).Order("page_index ASC").Find(&list).Error
	return list, err
}

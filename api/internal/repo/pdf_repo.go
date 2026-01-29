package repo

import (
	"errors"

	"pdf_parser/api/internal/models"

	"gorm.io/gorm"
)

var ErrPdfNotFound = errors.New("pdf not found")

type PdfRepo interface {
	Create(pdf *models.PDF) error
	GetByPdfID(pdfID string) (*models.PDF, error)
	Update(pdf *models.PDF) error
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

func (r *pdfRepo) GetByPdfID(pdfID string) (*models.PDF, error) {
	var pdf models.PDF
	err := r.db.Where("pdf_id = ?", pdfID).First(&pdf).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPdfNotFound
		}
		return nil, err
	}
	return &pdf, nil
}

func (r *pdfRepo) Update(pdf *models.PDF) error {
	return r.db.Save(pdf).Error
}

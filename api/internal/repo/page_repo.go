package repo

import (
	"pdf_parser/api/internal/models"

	"gorm.io/gorm"
)

type PageRepo interface {
	Create(page *models.Page) error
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

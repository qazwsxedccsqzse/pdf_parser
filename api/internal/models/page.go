package models

import (
	"time"
)

type Page struct {
	ID        uint      `gorm:"primaryKey"`
	PdfID     uint      `gorm:"not null;index:idx_pages_pdf_id"`
	PageIndex int       `gorm:"not null"`
	ImagePath string    `gorm:"size:512;not null"`
	TextPath  string    `gorm:"size:512;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (Page) TableName() string {
	return "pages"
}

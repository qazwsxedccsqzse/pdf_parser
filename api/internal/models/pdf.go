package models

import (
	"time"
)

const (
	PDFStatusPending    = "pending"
	PDFStatusProcessing = "processing"
	PDFStatusCompleted  = "completed"
)

type PDF struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null;index:idx_pdfs_user_id"`
	PdfID      string    `gorm:"size:36;uniqueIndex:idx_pdfs_pdf_id;not null"`
	Filename   string    `gorm:"size:512;not null"`
	TotalPages int       `gorm:"not null;default:0"`
	Status     string    `gorm:"size:32;not null;default:pending"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

func (PDF) TableName() string {
	return "pdfs"
}

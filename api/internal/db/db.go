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
	if err := db.AutoMigrate(&models.User{}, &models.PDF{}, &models.Page{}); err != nil {
		log.Printf("AutoMigrate: %v", err)
		return nil, err
	}
	return db, nil
}

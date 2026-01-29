package models

import (
	"time"
)

const (
	UserStateActive   = 1
	UserStateInactive = 2
)

type User struct {
	ID           uint      `gorm:"primaryKey"`
	Username     string    `gorm:"size:255;uniqueIndex:idx_users_username;not null"`
	Email        string    `gorm:"size:255;uniqueIndex:idx_users_email;not null"`
	PasswordHash string    `gorm:"size:255;column:password_hash;not null"`
	State        int       `gorm:"not null;default:2"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
}

func (User) TableName() string {
	return "users"
}

package models

import "gorm.io/gorm"

type Admin struct {
	gorm.Model
	Email        string `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"not null" json:"-"`
	Role         string `gorm:"default:admin" json:"role"`
	LastLoginAt  *int64 `json:"last_login_at"`
}

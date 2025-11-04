package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email       string `gorm:"uniqueIndex;not null" json:"email"`
	PasswordSHA string `gorm:"not null" json:"-"`
	Name        string `json:"name"`
	Role        string `gorm:"default:admin" json:"role"`
}

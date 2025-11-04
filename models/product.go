package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Title       string  `gorm:"not null" json:"title"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null" json:"price"`
	FileURL     string  `gorm:"type:text" json:"file_url"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`
}

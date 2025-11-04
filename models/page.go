package models

import "gorm.io/gorm"

type Page struct {
	gorm.Model
	Title    string `gorm:"not null" json:"title"`
	Slug     string `gorm:"uniqueIndex;not null" json:"slug"`
	Body     string `gorm:"type:text" json:"body"`
	AuthorID uint   `json:"author_id"`
}

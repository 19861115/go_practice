package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title   string `gorm:"size:255"`
	Content string `gorm:"type:text"`
	UserID  uint
}

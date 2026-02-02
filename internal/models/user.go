package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `gorm:"size:255"`
	Email    string `gorm:"size:255;uniqueIndex"`
	Password string `gorm:"size:255"`
	Posts    []Post `gorm:"foreignKey:UserID"`
}

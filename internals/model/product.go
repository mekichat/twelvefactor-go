package model

import "gorm.io/gorm"

type Product struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
	gorm.Model
}

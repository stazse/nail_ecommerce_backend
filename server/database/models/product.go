package models

import "gorm.io/gorm"

// Product 商品模型
type Product struct {
	gorm.Model
	Name        string `gorm:"not null"`
	Description string
	Price       float64 `gorm:"not null"`
	Stock       int     `gorm:"default:0"`
	ImageURL    string
	Status      string `gorm:"default:'active'"` // active: 上架, inactive: 下架
}

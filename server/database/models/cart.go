package models

import "gorm.io/gorm"

// Cart 购物车模型
type Cart struct {
    gorm.Model
    UserID    uint
    ProductID uint
    Quantity  int `gorm:"default:1"`
}
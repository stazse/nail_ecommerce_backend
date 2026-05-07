package models

import "gorm.io/gorm"

// Order 订单模型
type Order struct {
    gorm.Model
    UserID   uint
    Total    float64
    Status   string `gorm:"default:'pending'"`
    OrderItems []OrderItem
}

// OrderItem 订单项模型
type OrderItem struct {
    gorm.Model
    OrderID  uint
    ProductID uint
    Quantity int
    Price    float64
}
package models

import "gorm.io/gorm"

// Product 商品模型
type Product struct {
	ID          uint           `gorm:"primaryKey" json:"ID"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"not null" json:"Name"`
	Description string         `json:"Description"`
	Price       float64        `gorm:"not null" json:"Price"`
	Stock       int            `gorm:"default:0" json:"Stock"`
	ImageURL    string         `json:"ImageURL"`
	Status      string         `gorm:"default:'active'" json:"Status"` // active: 上架, inactive: 下架
}

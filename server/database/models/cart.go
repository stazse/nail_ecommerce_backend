package models

import "gorm.io/gorm"

// Cart 购物车模型
type Cart struct {
	gorm.Model
	UserID            uint    `gorm:"not null;uniqueIndex:idx_cart_user_product_config"`
	ProductID         uint    `gorm:"not null;uniqueIndex:idx_cart_user_product_config"`
	Quantity          int     `gorm:"not null;default:1"`
	NailProfileID     *uint   `gorm:"index"`
	StandardSize      string  `gorm:"size:8"`
	ShapeCode         string  `gorm:"size:32"`
	LengthCode        string  `gorm:"size:32"`
	Finish            string  `gorm:"size:16"`
	CustomizationNote string  `gorm:"size:1000"`
	ReferenceImages   string  `gorm:"type:text"`
	AdditionalPrice   float64 `gorm:"not null;default:0"`
	ConfigHash        string  `gorm:"size:64;not null;default:'standard';uniqueIndex:idx_cart_user_product_config"`
}

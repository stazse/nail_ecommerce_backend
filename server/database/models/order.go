package models

import "gorm.io/gorm"

// Order 订单模型
type Order struct {
	gorm.Model
	OrderNo    string `gorm:"index"`
	UserID     uint   `gorm:"not null;index"`
	Total      float64
	Status     string `gorm:"not null;default:'pending';index"`
	Address    string
	Phone      string
	Note       string
	OrderItems []OrderItem
}

// OrderItem 订单项模型
type OrderItem struct {
	gorm.Model
	OrderID             uint `gorm:"not null;index"`
	ProductID           uint `gorm:"not null"`
	ProductName         string
	ImageURL            string
	Quantity            int
	Price               float64
	BasePrice           float64
	AdditionalPrice     float64
	NailProfileID       *uint `gorm:"index"`
	ProfileName         string
	SizingMethod        string
	StandardSize        string
	ShapeCode           string
	ShapeName           string
	LengthCode          string
	LengthName          string
	Finish              string
	SizeSnapshot        string `gorm:"type:text"`
	ReferenceImages     string `gorm:"type:text"`
	CustomizationNote   string `gorm:"size:1000"`
	CustomizationStatus string `gorm:"size:32;not null;default:'not_required'"`
}

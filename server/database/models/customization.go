package models

import "gorm.io/gorm"

// NailProfile 保存一个使用人的十指尺寸，可被多款商品重复使用。
type NailProfile struct {
	gorm.Model
	UserID            uint                `gorm:"not null;index"`
	Name              string              `gorm:"size:80;not null"`
	MeasurementMethod string              `gorm:"size:32;not null"`
	StandardSize      string              `gorm:"size:8"`
	ReviewStatus      string              `gorm:"size:32;not null;default:'self_reported';index"`
	ReviewNote        string              `gorm:"size:500"`
	IsDefault         bool                `gorm:"not null;default:false"`
	Fingers           []NailProfileFinger `gorm:"constraint:OnDelete:CASCADE"`
	Images            []NailProfileImage  `gorm:"constraint:OnDelete:CASCADE"`
}

// NailProfileFinger 使用 0.1mm 为单位保存宽度，135 表示 13.5mm。
type NailProfileFinger struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	NailProfileID uint   `gorm:"not null;uniqueIndex:idx_profile_hand_finger" json:"-"`
	Hand          string `gorm:"size:8;not null;uniqueIndex:idx_profile_hand_finger" json:"hand"`
	Finger        string `gorm:"size:16;not null;uniqueIndex:idx_profile_hand_finger" json:"finger"`
	WidthTenthsMM int    `gorm:"not null" json:"width_tenths_mm"`
}

type NailProfileImage struct {
	gorm.Model
	NailProfileID uint   `gorm:"not null;index" json:"-"`
	Hand          string `gorm:"size:8" json:"hand"`
	Finger        string `gorm:"size:16" json:"finger"`
	ImageURL      string `gorm:"size:500;not null" json:"image_url"`
}

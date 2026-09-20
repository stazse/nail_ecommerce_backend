package models

// User 用户模型（使用物理删除，不使用软删除）
type User struct {
	ID          uint   `gorm:"primaryKey" json:"ID"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	Username    string `gorm:"not null;unique" json:"username"`
	Password    string `gorm:"not null" json:"password"`
	Role        string `gorm:"default:'user'" json:"role"`
	Nickname    string `json:"nickname"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Avatar      string `json:"avatar"`
	Enabled     bool   `gorm:"default:true" json:"enabled"`
	LastLoginAt string `json:"last_login_at"`
	LastLoginIP string `json:"last_login_ip"`
}
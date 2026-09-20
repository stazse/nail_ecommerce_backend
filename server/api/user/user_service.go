package user

import (
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"golang.org/x/crypto/bcrypt"
)

// CreateUser 创建用户（密码哈希存储）
func CreateUser(user *models.User) error {
	// 对密码进行哈希
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	return database.DB.Create(user).Error
}

// GetUserByUsername 根据用户名获取用户
func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("username =?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CheckPassword 验证密码是否正确
func CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

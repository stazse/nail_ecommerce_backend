package user

import (
	"nail_ecommerce_backend/database/models"
	"nail_ecommerce_backend/database"
)

// CreateUser 创建用户
func CreateUser(user *models.User) error {
    return database.DB.Create(user).Error
}

// GetUserByUsername 根据用户名获取用户
func GetUserByUsername(username string) (*models.User, error) {
    var user models.User
    err := database.DB.Where("username =?", username).First(&user).Error
    if err!= nil {
        return nil, err
    }
    return &user, nil
}
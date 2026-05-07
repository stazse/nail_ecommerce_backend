package user

import (
    "net/http"
	"nail_ecommerce_backend/database/models"
    "github.com/gin-gonic/gin"
)

// Register 用户注册
func Register(c *gin.Context) {
    var user models.User
    if err := c.ShouldBindJSON(&user); err!= nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
        return
    }

    if err := CreateUser(&user); err!= nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Registration successful"})
}

// Login 用户登录
func Login(c *gin.Context) {
    var user models.User
    if err := c.ShouldBindJSON(&user); err!= nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
        return
    }

    storedUser, err := GetUserByUsername(user.Username)
    if err!= nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed"})
        return
    }

    if storedUser.Password!= user.Password {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
}
package user

import (
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Register 用户注册
func Register(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := CreateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registration successful"})
}

// Login 用户登录
func Login(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	storedUser, err := GetUserByUsername(user.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed"})
		return
	}

	// 检查用户是否已启用
	if !storedUser.Enabled {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is disabled"})
		return
	}

	// 使用 bcrypt 验证密码
	if !CheckPassword(storedUser.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Login failed"})
		return
	}

	// 更新登录信息
	updateLoginInfo(storedUser.ID, c.ClientIP())

	// 返回用户信息（包含角色）
	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user": gin.H{
			"id":       storedUser.ID,
			"username": storedUser.Username,
			"role":     storedUser.Role,
		},
	})
}

// GetAllUsers 获取所有用户（管理员）- 支持分页和搜索
func GetAllUsers(c *gin.Context) {
	var users []models.User
	var total int64

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	// 直接从数据库表查询
	query := database.DB.Table("users")

	// 搜索条件
	if username := c.Query("username"); username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	if nickname := c.Query("nickname"); nickname != "" {
		query = query.Where("nickname LIKE ?", "%"+nickname+"%")
	}
	if phone := c.Query("phone"); phone != "" {
		query = query.Where("phone LIKE ?", "%"+phone+"%")
	}
	if email := c.Query("email"); email != "" {
		query = query.Where("email LIKE ?", "%"+email+"%")
	}

	// 获取总数
	query.Count(&total)

	// 分页查询
	err := query.Offset((page - 1) * size).Limit(size).Scan(&users).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users"})
		return
	}

	// 统一格式化时间
	for i := range users {
		if users[i].LastLoginAt != "" {
			if t, err := time.Parse(time.RFC3339, users[i].LastLoginAt); err == nil {
				users[i].LastLoginAt = t.Format("2006-01-02 15:04")
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// AddUser 新增用户（管理员）
func AddUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// 密码哈希
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	user.Password = string(hashedPassword)

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User created successfully"})
}

// ResetPassword 重置密码（管理员）
func ResetPassword(c *gin.Context) {
	userID := c.Param("id")
	var user models.User

	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 设置默认密码
	defaultPassword := "123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user.Password = string(hashedPassword)
	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

// SetUserEnable 设置用户启用状态
func SetUserEnable(c *gin.Context) {
	var req struct {
		ID     uint `json:"ID"`
		Enable int  `json:"enable"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "参数错误"})
		return
	}

	// 将 1/2 转换为 true/false
	enabled := req.Enable == 1

	// 使用原生 SQL 更新
	result := database.DB.Exec("UPDATE users SET enabled = ? WHERE id = ?", enabled, req.ID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "设置失败"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": -1, "msg": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "设置成功"})
}

// UpdateUser 更新用户信息（管理员）
func UpdateUser(c *gin.Context) {
	var updateData struct {
		ID       uint   `json:"ID"`
		Username string `json:"username"`
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Enabled  bool   `json:"enabled"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// 使用 Table 直接更新指定字段
	result := database.DB.Table("users").Where("id = ?", updateData.ID).Updates(map[string]interface{}{
		"enabled": updateData.Enabled,
	})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully"})
}

// DeleteUser 删除用户（管理员）
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	err := database.DB.Delete(&models.User{}, userID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// updateLoginInfo 更新用户登录信息
func updateLoginInfo(userID uint, ip string) {
	database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(models.User{
		LastLoginAt: time.Now().Format("2006-01-02 15:04"),
		LastLoginIP: ip,
	})
}

// SetUserRole 设置用户角色
func SetUserRole(c *gin.Context) {
	var req struct {
		ID   uint   `json:"ID"`
		Role string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// 验证角色值
	if req.Role != "user" && req.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role"})
		return
	}

	// 使用原生 SQL 更新角色
	result := database.DB.Exec("UPDATE users SET role = ? WHERE id = ?", req.Role, req.ID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update role"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role updated successfully"})
}
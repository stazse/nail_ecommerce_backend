package user

import (
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"nail_ecommerce_backend/middleware"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Register 用户注册
func Register(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	if len(input.Username) < 3 {
		response.Error(c, http.StatusBadRequest, 400, "用户名至少3个字符")
		return
	}
	if len(input.Password) < 6 {
		response.Error(c, http.StatusBadRequest, 400, "密码至少6个字符")
		return
	}

	user := models.User{
		Username: input.Username,
		Password: input.Password,
		Nickname: input.Nickname,
		Phone:    input.Phone,
		Email:    input.Email,
	}
	if err := CreateUser(&user); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "注册失败，用户名可能已存在")
		return
	}
	response.SuccessWithMsg(c, "注册成功", nil)
}

// Login 用户登录
func Login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}

	storedUser, err := GetUserByUsername(input.Username)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, 401, "用户名或密码错误")
		return
	}

	if !storedUser.Enabled {
		response.Error(c, http.StatusForbidden, 403, "账号已被禁用")
		return
	}

	if !CheckPassword(storedUser.Password, input.Password) {
		response.Error(c, http.StatusUnauthorized, 401, "用户名或密码错误")
		return
	}

	token, err := middleware.GenerateToken(storedUser.ID, storedUser.Username, storedUser.Role)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "生成令牌失败")
		return
	}

	updateLoginInfo(storedUser.ID, c.ClientIP())

	response.Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       storedUser.ID,
			"username": storedUser.Username,
			"nickname": storedUser.Nickname,
			"phone":    storedUser.Phone,
			"email":    storedUser.Email,
			"role":     storedUser.Role,
			"avatar":   storedUser.Avatar,
		},
	})
}

// GetAllUsers 获取所有用户（管理员）
func GetAllUsers(c *gin.Context) {
	var users []models.User
	var total int64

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

	query := database.DB.Table("users")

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

	query.Count(&total)

	err := query.Offset((page - 1) * size).Limit(size).Scan(&users).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取用户列表失败")
		return
	}

	for i := range users {
		if users[i].LastLoginAt != "" {
			if t, err := time.Parse(time.RFC3339, users[i].LastLoginAt); err == nil {
				users[i].LastLoginAt = t.Format("2006-01-02 15:04")
			}
		}
	}

	response.Success(c, gin.H{
		"list":  users,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// AddUser 新增用户（管理员）
func AddUser(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Role     string `json:"role"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	if len(input.Username) < 3 {
		response.Error(c, http.StatusBadRequest, 400, "用户名至少3个字符")
		return
	}
	if len(input.Password) < 6 {
		response.Error(c, http.StatusBadRequest, 400, "密码至少6个字符")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "密码加密失败")
		return
	}

	user := models.User{
		Username: input.Username,
		Password: string(hashedPassword),
		Nickname: input.Nickname,
		Phone:    input.Phone,
		Email:    input.Email,
		Role:     input.Role,
	}
	if input.Role == "" {
		user.Role = "user"
	}
	if user.Role != "user" && user.Role != "admin" {
		response.Error(c, http.StatusBadRequest, 400, "无效的角色")
		return
	}

	if err := database.DB.Create(&user).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "创建用户失败，用户名可能已存在")
		return
	}
	response.SuccessWithMsg(c, "用户创建成功", nil)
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
		Enabled  *bool  `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}

	updates := map[string]interface{}{}
	if updateData.Username != "" {
		if len(updateData.Username) < 3 {
			response.Error(c, http.StatusBadRequest, 400, "用户名至少3个字符")
			return
		}
		updates["username"] = updateData.Username
	}
	updates["nickname"] = updateData.Nickname
	updates["phone"] = updateData.Phone
	updates["email"] = updateData.Email
	if updateData.Role != "" {
		if updateData.Role != "user" && updateData.Role != "admin" {
			response.Error(c, http.StatusBadRequest, 400, "无效的角色")
			return
		}
		updates["role"] = updateData.Role
	}
	if updateData.Enabled != nil {
		updates["enabled"] = *updateData.Enabled
	}

	result := database.DB.Table("users").Where("id = ?", updateData.ID).Updates(updates)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新用户失败")
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	response.SuccessWithMsg(c, "用户更新成功", nil)
}

// DeleteUser 删除用户（管理员）
func DeleteUser(c *gin.Context) {
	userID := c.Param("id")
	if strconv.FormatUint(uint64(c.GetUint("userID")), 10) == userID {
		response.Error(c, http.StatusBadRequest, 400, "不能删除当前登录的管理员")
		return
	}
	result := database.DB.Delete(&models.User{}, userID)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, "删除用户失败")
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	response.SuccessWithMsg(c, "用户删除成功", nil)
}

// ResetPassword 重置密码（管理员）
func ResetPassword(c *gin.Context) {
	userID := c.Param("id")
	var user models.User
	var input struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || len(input.Password) < 6 {
		response.Error(c, http.StatusBadRequest, 400, "新密码至少6个字符")
		return
	}

	if err := database.DB.First(&user, userID).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "用户不存在")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "密码加密失败")
		return
	}

	user.Password = string(hashedPassword)
	if err := database.DB.Save(&user).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "重置密码失败")
		return
	}
	response.SuccessWithMsg(c, "密码已重置", nil)
}

// SetUserEnable 设置用户启用状态
func SetUserEnable(c *gin.Context) {
	var req struct {
		ID     uint `json:"ID"`
		Enable int  `json:"enable"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "参数错误")
		return
	}

	enabled := req.Enable == 1
	if req.ID == c.GetUint("userID") && !enabled {
		response.Error(c, http.StatusBadRequest, 400, "不能禁用当前登录的管理员")
		return
	}
	result := database.DB.Exec("UPDATE users SET enabled = ? WHERE id = ?", enabled, req.ID)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, "设置失败")
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	response.SuccessWithMsg(c, "设置成功", nil)
}

// SetUserRole 设置用户角色
func SetUserRole(c *gin.Context) {
	var req struct {
		ID   uint   `json:"ID"`
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}

	if req.Role != "user" && req.Role != "admin" {
		response.Error(c, http.StatusBadRequest, 400, "无效的角色")
		return
	}
	if req.ID == c.GetUint("userID") && req.Role != "admin" {
		response.Error(c, http.StatusBadRequest, 400, "不能降低当前登录管理员的权限")
		return
	}

	result := database.DB.Exec("UPDATE users SET role = ? WHERE id = ?", req.Role, req.ID)
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新角色失败")
		return
	}
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "用户不存在")
		return
	}
	response.SuccessWithMsg(c, "角色更新成功", nil)
}

// updateLoginInfo 更新用户登录信息
func updateLoginInfo(userID uint, ip string) {
	now := time.Now().Format("2006-01-02 15:04")
	database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"last_login_at": now,
		"last_login_ip": ip,
	})
}

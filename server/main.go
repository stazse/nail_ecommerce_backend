package main

import (
	"nail_ecommerce_backend/api/product"
	"nail_ecommerce_backend/api/user"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	r := gin.Default()

	// 添加 CORS 中间件
	r.Use(cors.Default())

	// 禁用末尾斜杠重定向
  	r.RedirectTrailingSlash = false

	api := r.Group("/api")

	// 添加静态文件服务
	r.Static("/uploads", "./uploads")
	{
		userGroup := api.Group("/user")
		{
			userGroup.POST("/register", user.Register)
			userGroup.POST("/login", user.Login)
		}

		productGroup := api.Group("/product")
		{
			productGroup.POST("", product.AddProduct)
			productGroup.GET("", product.GetProducts)
		}

		// 管理员路由
		adminGroup := api.Group("/admin")
		{
			// 用户管理
			adminGroup.GET("/users", user.GetAllUsers)
			adminGroup.POST("/users", user.AddUser)
			adminGroup.PUT("/users", user.UpdateUser)
			adminGroup.DELETE("/users/:id", user.DeleteUser)
			adminGroup.POST("/users/:id/reset-password", user.ResetPassword)
			adminGroup.POST("/users/enable", user.SetUserEnable)
			adminGroup.POST("/users/role", user.SetUserRole)

			// 商品管理
			adminGroup.PUT("/products", product.UpdateProduct)
			adminGroup.DELETE("/products/:id", product.DeleteProduct)
			adminGroup.POST("/products/:id/status", product.ToggleProductStatus)

			// 首页统计
			adminGroup.GET("/dashboard", getDashboardStats)
		}
	}

	r.Run(":8080")
}

// getDashboardStats 获取仪表盘统计数据
func getDashboardStats(c *gin.Context) {
	// 统计数据
	var stats = gin.H{}

	// 商品数量
	var productCount int64
	database.DB.Model(&models.Product{}).Count(&productCount)
	stats["productCount"] = productCount

	// 用户数量
	var userCount int64
	database.DB.Model(&models.User{}).Count(&userCount)
	stats["userCount"] = userCount

	// 订单数量
	var orderCount int64
	database.DB.Model(&models.Order{}).Count(&orderCount)
	stats["orderCount"] = orderCount

	// 今日订单数
	var todayOrderCount int64
	database.DB.Model(&models.Order{}).Where("DATE(created_at) = DATE('now')").Count(&todayOrderCount)
	stats["todayOrderCount"] = todayOrderCount

	c.JSON(http.StatusOK, stats)
}

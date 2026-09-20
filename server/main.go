package main

import (
	"nail_ecommerce_backend/api/cart"
	"nail_ecommerce_backend/api/order"
	"nail_ecommerce_backend/api/product"
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/api/user"
	"nail_ecommerce_backend/config"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"nail_ecommerce_backend/middleware"
	"os"
	"path/filepath"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.Init()
	database.InitDB()

	r := gin.Default()
	r.Use(cors.Default())
	r.RedirectTrailingSlash = false
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	// 公开路由
	{
		api.POST("/user/register", user.Register)
		api.POST("/user/login", user.Login)
		api.GET("/product", product.GetProducts)
		api.GET("/product/search", product.SearchProducts)
	}

	// 用户路由（需登录）
	authGroup := api.Group("")
	authGroup.Use(middleware.AuthMiddleware())
	{
		authGroup.GET("/cart", cart.GetCart)
		authGroup.POST("/cart", cart.AddToCart)
		authGroup.PUT("/cart/:id", cart.UpdateCartItem)
		authGroup.DELETE("/cart/:id", cart.RemoveFromCart)
		authGroup.DELETE("/cart", cart.ClearCart)

		authGroup.POST("/order", order.CreateOrder)
		authGroup.GET("/order", order.GetOrders)
		authGroup.GET("/order/:id", order.GetOrderDetail)
		authGroup.PUT("/order/:id/cancel", order.CancelOrder)
	}

	// 管理员路由
	adminGroup := api.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
	{
		adminGroup.GET("/users", user.GetAllUsers)
		adminGroup.POST("/users", user.AddUser)
		adminGroup.PUT("/users", user.UpdateUser)
		adminGroup.DELETE("/users/:id", user.DeleteUser)
		adminGroup.POST("/users/:id/reset-password", user.ResetPassword)
		adminGroup.POST("/users/enable", user.SetUserEnable)
		adminGroup.POST("/users/role", user.SetUserRole)

		adminGroup.POST("/products", product.AddProduct)
		adminGroup.PUT("/products", product.UpdateProduct)
		adminGroup.DELETE("/products/:id", product.DeleteProduct)
		adminGroup.POST("/products/:id/status", product.ToggleProductStatus)

		adminGroup.GET("/orders", order.GetAllOrders)

		adminGroup.GET("/dashboard", getDashboardStats)
	}

	// 生产环境：serve 前端构建产物
	distDir := config.AppConfig.FrontendDistDir
	if _, err := os.Stat(distDir); err == nil {
		r.Static("/assets", filepath.Join(distDir, "assets"))
		r.StaticFile("/favicon.ico", filepath.Join(distDir, "favicon.ico"))
		r.NoRoute(func(c *gin.Context) {
			c.File(filepath.Join(distDir, "index.html"))
		})
	}

	r.Run(":" + config.AppConfig.ServerPort)
}

// getDashboardStats 获取仪表盘统计数据
func getDashboardStats(c *gin.Context) {
	var productCount, userCount, orderCount, todayOrderCount int64

	database.DB.Model(&models.Product{}).Count(&productCount)
	database.DB.Model(&models.User{}).Count(&userCount)
	database.DB.Model(&models.Order{}).Count(&orderCount)
	database.DB.Model(&models.Order{}).Where("DATE(created_at) = DATE('now')").Count(&todayOrderCount)

	response.Success(c, gin.H{
		"productCount":    productCount,
		"userCount":       userCount,
		"orderCount":      orderCount,
		"todayOrderCount": todayOrderCount,
	})
}

package main

import (
	"nail_ecommerce_backend/api/cart"
	"nail_ecommerce_backend/api/customization"
	"nail_ecommerce_backend/api/dashboard"
	"nail_ecommerce_backend/api/order"
	"nail_ecommerce_backend/api/product"
	"nail_ecommerce_backend/api/user"
	"nail_ecommerce_backend/config"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/middleware"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.Init()
	database.InitDB()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     config.AppConfig.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))
	r.RedirectTrailingSlash = false
	r.Static("/uploads", config.AppConfig.UploadDir)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	// 公开路由
	{
		api.POST("/user/register", user.Register)
		api.POST("/user/login", user.Login)
		api.GET("/product", product.GetProducts)
		api.GET("/product/search", product.SearchProducts)
		api.GET("/product/:id", product.GetProduct)
		api.GET("/customization/options", customization.GetOptions)
	}

	// 用户路由（需登录）
	authGroup := api.Group("")
	authGroup.Use(middleware.AuthMiddleware())
	{
		authGroup.GET("/cart", cart.GetCart)
		authGroup.POST("/cart", cart.AddToCart)
		authGroup.PUT("/cart/:id", cart.UpdateCartItem)
		authGroup.PUT("/cart/:id/customization", cart.UpdateCartCustomization)
		authGroup.DELETE("/cart/:id", cart.RemoveFromCart)
		authGroup.DELETE("/cart", cart.ClearCart)

		authGroup.GET("/nail-profiles", customization.GetProfiles)
		authGroup.POST("/nail-profiles", customization.CreateProfile)
		authGroup.GET("/nail-profiles/:id", customization.GetProfile)
		authGroup.PUT("/nail-profiles/:id", customization.UpdateProfile)
		authGroup.DELETE("/nail-profiles/:id", customization.DeleteProfile)
		authGroup.POST("/nail-profiles/:id/images", customization.UploadProfileImage)
		authGroup.POST("/customization/reference-images", customization.UploadReferenceImage)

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
		adminGroup.GET("/products", product.GetAdminProducts)
		adminGroup.PUT("/products", product.UpdateProduct)
		adminGroup.DELETE("/products/:id", product.DeleteProduct)
		adminGroup.POST("/products/:id/status", product.ToggleProductStatus)

		adminGroup.GET("/orders", order.GetAllOrders)
		adminGroup.GET("/orders/:id", order.GetAdminOrderDetail)
		adminGroup.PUT("/orders/:id/status", order.UpdateOrderStatus)

		adminGroup.GET("/dashboard", dashboard.GetStats)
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

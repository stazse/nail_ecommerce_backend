package main

import (
	"nail_ecommerce_backend/api/product"
	"nail_ecommerce_backend/api/user"
	"nail_ecommerce_backend/database"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	r := gin.Default()

	api := r.Group("/api")
	{
		userGroup := api.Group("/user")
		{
			userGroup.POST("/register", user.Register)
			userGroup.POST("/login", user.Login)
		}

		productGroup := api.Group("/product")
		{
			productGroup.POST("/", product.AddProduct)
			productGroup.GET("/", product.GetProducts)
		}
	}

	r.Run(":8080")
}

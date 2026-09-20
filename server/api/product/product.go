package product

import (
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AddProduct 添加商品
func AddProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := CreateProduct(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added successfully"})
}

// GetProducts 获取商品列表
func GetProducts(c *gin.Context) {
	products, err := GetAllProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	c.JSON(http.StatusOK, products)
}

// UpdateProduct 更新商品信息
func UpdateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	err := database.DB.Save(&product).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
}

// DeleteProduct 删除商品
func DeleteProduct(c *gin.Context) {
	productID := c.Param("id")
	err := database.DB.Delete(&models.Product{}, productID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

// ToggleProductStatus 上下架商品
func ToggleProductStatus(c *gin.Context) {
	productID := c.Param("id")
	var product models.Product
	err := database.DB.First(&product, productID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Product not found"})
		return
	}
	// 切换状态
	product.Status = map[bool]string{true: "active", false: "inactive"}[product.Status == "inactive"]
	database.DB.Save(&product)
	c.JSON(http.StatusOK, gin.H{"message": "Product status updated", "status": product.Status})
}

package product

import (
	"fmt"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func AddProduct(c *gin.Context) {
	var product models.Product

	// 尝试从表单获取数据
	name := c.PostForm("Name")
	price, _ := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("Stock"))
	description := c.PostForm("Description")
	status := c.PostForm("Status")

	product.Name = name
	product.Price = price
	product.Stock = stock
	product.Description = description
	product.Status = status

	// 处理文件上传
	file, err := c.FormFile("image")
	if err == nil {
		// 创建上传目录
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, os.ModePerm)

		// 生成文件名
		fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		filePath := filepath.Join(uploadDir, fileName)

		// 保存文件
		if err := c.SaveUploadedFile(file, filePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
			return
		}

		// 设置图片URL
		product.ImageURL = "/uploads/" + fileName
	}

	if err := CreateProduct(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added successfully"})
}

// GetProducts 获取商品列表
func GetProducts(c *gin.Context) {
  status := c.Query("status")
  
  var products []models.Product
  query := database.DB
  
  if status != "" && status != "all" {
    query = query.Where("status = ?", status)
  }
  
  if err := query.Find(&products).Error; err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
    return
  }
  
  c.JSON(http.StatusOK, gin.H{
    "data":  products,
    "total": len(products),
  })
}

// UpdateProduct 更新商品信息
func UpdateProduct(c *gin.Context) {
	var product models.Product

	// 尝试从表单获取数据
	id, _ := strconv.Atoi(c.PostForm("ID"))
	name := c.PostForm("Name")
	price, _ := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("Stock"))
	description := c.PostForm("Description")
	status := c.PostForm("Status")

	product.ID = uint(id)
	product.Name = name
	product.Price = price
	product.Stock = stock
	product.Description = description
	product.Status = status

	// 处理文件上传
	file, err := c.FormFile("image")
	if err == nil {
		// 创建上传目录
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, os.ModePerm)

		// 生成文件名
		fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		filePath := filepath.Join(uploadDir, fileName)

		// 保存文件
		if err := c.SaveUploadedFile(file, filePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
			return
		}

		// 设置图片URL
		product.ImageURL = "/uploads/" + fileName
	}

	if err := UpdateProductInDB(&product); err != nil {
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
	if err := database.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 切换状态
	product.Status = map[string]string{
		"active":   "inactive",
		"inactive": "active",
	}[product.Status]

	if err := database.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status updated successfully"})
}

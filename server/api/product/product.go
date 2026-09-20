package product

import (
	"fmt"
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// AddProduct 新增商品
func AddProduct(c *gin.Context) {
	name := c.PostForm("Name")
	price, _ := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("Stock"))
	description := c.PostForm("Description")
	status := c.PostForm("Status")

	if name == "" {
		response.Error(c, http.StatusBadRequest, 400, "商品名称不能为空")
		return
	}
	if price <= 0 {
		response.Error(c, http.StatusBadRequest, 400, "商品价格必须大于0")
		return
	}
	if stock < 0 {
		response.Error(c, http.StatusBadRequest, 400, "库存不能为负数")
		return
	}

	product := models.Product{
		Name:        name,
		Price:       price,
		Stock:       stock,
		Description: description,
		Status:      status,
	}

	file, err := c.FormFile("image")
	if err == nil {
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, os.ModePerm)

		fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		filePath := filepath.Join(uploadDir, fileName)

		if err := c.SaveUploadedFile(file, filePath); err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "图片保存失败")
			return
		}
		product.ImageURL = "/uploads/" + fileName
	}

	if err := CreateProduct(&product); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "添加商品失败")
		return
	}
	response.SuccessWithMsg(c, "商品添加成功", nil)
}

// GetProducts 获取商品列表
func GetProducts(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}

	var products []models.Product
	var total int64

	query := database.DB.Model(&models.Product{})
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	if err := query.Offset((page - 1) * size).Limit(size).Find(&products).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取商品列表失败")
		return
	}

	response.Success(c, gin.H{
		"list":  products,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// SearchProducts 搜索商品
func SearchProducts(c *gin.Context) {
	keyword := c.Query("keyword")

	var products []models.Product
	query := database.DB.Model(&models.Product{}).Where("status = ?", "active")
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := query.Find(&products).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "搜索失败")
		return
	}

	response.Success(c, gin.H{
		"list":  products,
		"total": len(products),
	})
}

// UpdateProduct 更新商品
func UpdateProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.PostForm("ID"))
	name := c.PostForm("Name")
	price, _ := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, _ := strconv.Atoi(c.PostForm("Stock"))
	description := c.PostForm("Description")
	status := c.PostForm("Status")

	if name == "" {
		response.Error(c, http.StatusBadRequest, 400, "商品名称不能为空")
		return
	}

	product := models.Product{
		ID:          uint(id),
		Name:        name,
		Price:       price,
		Stock:       stock,
		Description: description,
		Status:      status,
	}

	file, err := c.FormFile("image")
	if err == nil {
		uploadDir := "./uploads"
		os.MkdirAll(uploadDir, os.ModePerm)

		fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		filePath := filepath.Join(uploadDir, fileName)

		if err := c.SaveUploadedFile(file, filePath); err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "图片保存失败")
			return
		}
		product.ImageURL = "/uploads/" + fileName
	}

	if err := UpdateProductInDB(&product); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新商品失败")
		return
	}
	response.SuccessWithMsg(c, "商品更新成功", nil)
}

// DeleteProduct 删除商品
func DeleteProduct(c *gin.Context) {
	productID := c.Param("id")
	err := database.DB.Delete(&models.Product{}, productID).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "删除商品失败")
		return
	}
	response.SuccessWithMsg(c, "商品删除成功", nil)
}

// ToggleProductStatus 上下架商品
func ToggleProductStatus(c *gin.Context) {
	productID := c.Param("id")

	var product models.Product
	if err := database.DB.First(&product, productID).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在")
		return
	}

	if product.Status == "active" {
		product.Status = "inactive"
	} else {
		product.Status = "active"
	}

	if err := database.DB.Save(&product).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新状态失败")
		return
	}
	response.SuccessWithMsg(c, "状态更新成功", gin.H{"status": product.Status})
}

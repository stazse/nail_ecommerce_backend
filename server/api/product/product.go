package product

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/config"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const maxImageSize = 5 << 20

var allowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

func AddProduct(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("Name"))
	price, priceErr := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, stockErr := strconv.Atoi(c.PostForm("Stock"))
	status := normalizeStatus(c.PostForm("Status"))
	if name == "" {
		response.Error(c, http.StatusBadRequest, 400, "商品名称不能为空")
		return
	}
	if priceErr != nil || price <= 0 {
		response.Error(c, http.StatusBadRequest, 400, "商品价格必须大于0")
		return
	}
	if stockErr != nil || stock < 0 {
		response.Error(c, http.StatusBadRequest, 400, "库存不能为负数")
		return
	}

	product := models.Product{
		Name:        name,
		Price:       price,
		Stock:       stock,
		Description: strings.TrimSpace(c.PostForm("Description")),
		Status:      status,
	}

	if file, err := c.FormFile("image"); err == nil {
		imageURL, saveErr := saveProductImage(c, file)
		if saveErr != nil {
			response.Error(c, http.StatusBadRequest, 400, saveErr.Error())
			return
		}
		product.ImageURL = imageURL
	} else if !errors.Is(err, http.ErrMissingFile) {
		response.Error(c, http.StatusBadRequest, 400, "读取商品图片失败")
		return
	}

	if err := database.DB.Create(&product).Error; err != nil {
		removeUploadedImage(product.ImageURL)
		response.Error(c, http.StatusInternalServerError, 500, "添加商品失败")
		return
	}
	response.SuccessWithMsg(c, "商品添加成功", product)
}

func GetProducts(c *gin.Context) {
	page, size := pagination(c)
	var products []models.Product
	var total int64
	query := database.DB.Model(&models.Product{}).Where("status = ?", "active")
	if err := query.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取商品列表失败")
		return
	}
	if err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&products).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取商品列表失败")
		return
	}
	response.Success(c, gin.H{"list": products, "total": total, "page": page, "size": size})
}

func GetAdminProducts(c *gin.Context) {
	page, size := pagination(c)
	status := c.Query("status")
	var products []models.Product
	var total int64
	query := database.DB.Model(&models.Product{})
	if status == "active" || status == "inactive" {
		query = query.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取商品列表失败")
		return
	}
	if err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&products).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取商品列表失败")
		return
	}
	response.Success(c, gin.H{"list": products, "total": total, "page": page, "size": size})
}

func GetProduct(c *gin.Context) {
	var product models.Product
	if err := database.DB.Where("id = ? AND status = ?", c.Param("id"), "active").First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, http.StatusNotFound, 404, "商品不存在或已下架")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, "获取商品失败")
		return
	}
	response.Success(c, product)
}

func SearchProducts(c *gin.Context) {
	page, size := pagination(c)
	keyword := strings.TrimSpace(c.Query("keyword"))
	var products []models.Product
	var total int64
	query := database.DB.Model(&models.Product{}).Where("status = ?", "active")
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "搜索失败")
		return
	}
	if err := query.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&products).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "搜索失败")
		return
	}
	response.Success(c, gin.H{"list": products, "total": total, "page": page, "size": size})
}

func UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.PostForm("ID"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, http.StatusBadRequest, 400, "商品ID无效")
		return
	}
	var product models.Product
	if err := database.DB.First(&product, uint(id)).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在")
		return
	}

	name := strings.TrimSpace(c.PostForm("Name"))
	price, priceErr := strconv.ParseFloat(c.PostForm("Price"), 64)
	stock, stockErr := strconv.Atoi(c.PostForm("Stock"))
	if name == "" || priceErr != nil || price <= 0 || stockErr != nil || stock < 0 {
		response.Error(c, http.StatusBadRequest, 400, "商品名称、价格或库存无效")
		return
	}

	updates := map[string]interface{}{
		"name": name, "price": price, "stock": stock,
		"description": strings.TrimSpace(c.PostForm("Description")),
		"status":      normalizeStatus(c.PostForm("Status")),
	}
	newImageURL := ""
	if file, fileErr := c.FormFile("image"); fileErr == nil {
		newImageURL, err = saveProductImage(c, file)
		if err != nil {
			response.Error(c, http.StatusBadRequest, 400, err.Error())
			return
		}
		updates["image_url"] = newImageURL
	} else if !errors.Is(fileErr, http.ErrMissingFile) {
		response.Error(c, http.StatusBadRequest, 400, "读取商品图片失败")
		return
	}

	if err := database.DB.Model(&product).Updates(updates).Error; err != nil {
		removeUploadedImage(newImageURL)
		response.Error(c, http.StatusInternalServerError, 500, "更新商品失败")
		return
	}
	if newImageURL != "" && product.ImageURL != "" {
		removeUploadedImage(product.ImageURL)
	}
	response.SuccessWithMsg(c, "商品更新成功", nil)
}

func DeleteProduct(c *gin.Context) {
	var product models.Product
	if err := database.DB.First(&product, c.Param("id")).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在")
		return
	}
	if err := database.DB.Delete(&product).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "删除商品失败")
		return
	}
	response.SuccessWithMsg(c, "商品删除成功", nil)
}

func ToggleProductStatus(c *gin.Context) {
	var product models.Product
	if err := database.DB.First(&product, c.Param("id")).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在")
		return
	}
	status := "active"
	if product.Status == "active" {
		status = "inactive"
	}
	if err := database.DB.Model(&product).Update("status", status).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新状态失败")
		return
	}
	response.SuccessWithMsg(c, "状态更新成功", gin.H{"status": status})
}

func pagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "12"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 12
	}
	if size > 100 {
		size = 100
	}
	return page, size
}

func normalizeStatus(status string) string {
	if status == "inactive" {
		return "inactive"
	}
	return "active"
}

func saveProductImage(c *gin.Context, file *multipart.FileHeader) (string, error) {
	if file.Size <= 0 || file.Size > maxImageSize {
		return "", errors.New("图片大小必须在5MB以内")
	}
	source, err := file.Open()
	if err != nil {
		return "", errors.New("读取商品图片失败")
	}
	defer source.Close()
	header := make([]byte, 512)
	readSize, readErr := source.Read(header)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return "", errors.New("读取商品图片失败")
	}
	contentType := http.DetectContentType(header[:readSize])
	if !allowedImageTypes[contentType] {
		return "", errors.New("仅支持 JPEG、PNG 或 WebP 图片")
	}

	extension := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[contentType]
	if err := os.MkdirAll(config.AppConfig.UploadDir, 0o755); err != nil {
		return "", errors.New("创建上传目录失败")
	}
	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), extension)
	filePath := filepath.Join(config.AppConfig.UploadDir, fileName)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		return "", errors.New("图片保存失败")
	}
	return "/uploads/" + fileName, nil
}

func removeUploadedImage(imageURL string) {
	if imageURL == "" || !strings.HasPrefix(imageURL, "/uploads/") {
		return
	}
	fileName := filepath.Base(strings.TrimPrefix(imageURL, "/uploads/"))
	_ = os.Remove(filepath.Join(config.AppConfig.UploadDir, fileName))
}

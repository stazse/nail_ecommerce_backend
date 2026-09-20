package cart

import (
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetCart 获取当前用户的购物车
func GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	type CartItem struct {
		ID          uint    `json:"id"`
		ProductID   uint    `json:"product_id"`
		Name        string  `json:"name"`
		ImageURL    string  `json:"image_url"`
		Price       float64 `json:"price"`
		Quantity    int     `json:"quantity"`
		Stock       int     `json:"stock"`
	}

	var items []CartItem
	database.DB.Table("carts").
		Select("carts.id, carts.product_id, carts.quantity, products.name, products.image_url, products.price, products.stock").
		Joins("JOIN products ON products.id = carts.product_id").
		Where("carts.user_id = ?", userID).
		Scan(&items)

	if items == nil {
		items = []CartItem{}
	}

	response.Success(c, gin.H{"items": items})
}

// AddToCart 添加到购物车
func AddToCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	// 验证商品是否存在且上架
	var product models.Product
	if err := database.DB.Where("id = ? AND status = ?", req.ProductID, "active").First(&product).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在或已下架")
		return
	}

	// 检查是否已在购物车中
	var existing models.Cart
	if err := database.DB.Where("user_id = ? AND product_id = ?", userID, req.ProductID).First(&existing).Error; err == nil {
		// 已存在，增加数量
		database.DB.Model(&existing).Update("quantity", existing.Quantity+req.Quantity)
		response.SuccessWithMsg(c, "已更新购物车数量", nil)
		return
	}

	cart := models.Cart{
		UserID:    userID.(uint),
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}
	database.DB.Create(&cart)
	response.SuccessWithMsg(c, "已添加到购物车", nil)
}

// UpdateCartItem 更新购物车项数量
func UpdateCartItem(c *gin.Context) {
	userID, _ := c.Get("userID")
	cartID := c.Param("id")

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}

	var cart models.Cart
	if err := database.DB.Where("id = ? AND user_id = ?", cartID, userID).First(&cart).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "购物车项不存在")
		return
	}

	if req.Quantity <= 0 {
		database.DB.Delete(&cart)
		response.SuccessWithMsg(c, "已移除该商品", nil)
		return
	}

	database.DB.Model(&cart).Update("quantity", req.Quantity)
	response.SuccessWithMsg(c, "已更新数量", nil)
}

// RemoveFromCart 从购物车移除
func RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	cartID := c.Param("id")

	result := database.DB.Where("id = ? AND user_id = ?", cartID, userID).Delete(&models.Cart{})
	if result.RowsAffected == 0 {
		response.Error(c, http.StatusNotFound, 404, "购物车项不存在")
		return
	}
	response.SuccessWithMsg(c, "已移除", nil)
}

// ClearCart 清空购物车
func ClearCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	database.DB.Where("user_id = ?", userID).Delete(&models.Cart{})
	response.SuccessWithMsg(c, "购物车已清空", nil)
}


package order

import (
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateOrder 创建订单
func CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		Items   []struct {
			ProductID uint `json:"product_id"`
			Quantity  int  `json:"quantity"`
		} `json:"items"`
		Address string `json:"address"`
		Phone   string `json:"phone"`
		Note    string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Items) == 0 {
		response.Error(c, http.StatusBadRequest, 400, "订单商品不能为空")
		return
	}

	var total float64
	type itemInfo struct {
		product models.Product
		qty     int
	}
	var itemInfos []itemInfo

	for _, it := range req.Items {
		var product models.Product
		if err := database.DB.Where("id = ? AND status = ?", it.ProductID, "active").First(&product).Error; err != nil {
			response.Error(c, http.StatusBadRequest, 400, "商品不存在或已下架")
			return
		}
		if product.Stock < it.Quantity {
			response.Error(c, http.StatusBadRequest, 400, product.Name+" 库存不足")
			return
		}
		total += product.Price * float64(it.Quantity)
		itemInfos = append(itemInfos, itemInfo{product, it.Quantity})
	}

	var order models.Order
	tx := database.DB.Begin()

	order.UserID = userID.(uint)
	order.Total = total
	order.Status = "pending"
	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		response.Error(c, http.StatusInternalServerError, 500, "创建订单失败")
		return
	}

	for _, info := range itemInfos {
		item := models.OrderItem{
			OrderID:   order.ID,
			ProductID: info.product.ID,
			Quantity:  info.qty,
			Price:     info.product.Price,
		}
		if err := tx.Create(&item).Error; err != nil {
			tx.Rollback()
			response.Error(c, http.StatusInternalServerError, 500, "创建订单失败")
			return
		}
		tx.Model(&info.product).Update("stock", info.product.Stock-info.qty)
	}

	tx.Where("user_id = ?", userID).Delete(&models.Cart{})
	tx.Commit()

	response.SuccessWithMsg(c, "订单创建成功", gin.H{"order_id": order.ID, "total": total})
}

// GetOrders 获取用户订单列表
func GetOrders(c *gin.Context) {
	userID, _ := c.Get("userID")

	var orders []models.Order
	database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&orders)

	type orderWithItems struct {
		models.Order
		Items []models.OrderItem `json:"items"`
	}

	var result []orderWithItems
	for _, o := range orders {
		var items []models.OrderItem
		database.DB.Where("order_id = ?", o.ID).Find(&items)
		result = append(result, orderWithItems{o, items})
	}

	if result == nil {
		result = []orderWithItems{}
	}

	response.Success(c, gin.H{"list": result, "total": len(result)})
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(c *gin.Context) {
	userID, _ := c.Get("userID")
	orderID := c.Param("id")

	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "订单不存在")
		return
	}

	var items []models.OrderItem
	database.DB.Where("order_id = ?", order.ID).Find(&items)

	response.Success(c, gin.H{"order": order, "items": items})
}

// CancelOrder 取消订单
func CancelOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	orderID := c.Param("id")

	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "订单不存在")
		return
	}
	if order.Status != "pending" {
		response.Error(c, http.StatusBadRequest, 400, "只能取消待处理订单")
		return
	}

	tx := database.DB.Begin()

	order.Status = "cancelled"
	tx.Save(&order)

	var items []models.OrderItem
	tx.Where("order_id = ?", order.ID).Find(&items)
	for _, item := range items {
		tx.Model(&models.Product{}).Where("id = ?", item.ProductID).Update("stock", database.DB.Raw("stock + ?", item.Quantity))
	}

	tx.Commit()
	response.SuccessWithMsg(c, "订单已取消", nil)
}

// GetAllOrders 获取所有订单（管理员）
func GetAllOrders(c *gin.Context) {
	var orders []models.Order
	database.DB.Order("created_at DESC").Find(&orders)

	type orderWithUser struct {
		models.Order
		Username string             `json:"username"`
		Items    []models.OrderItem `json:"items"`
	}

	var result []orderWithUser
	for _, o := range orders {
		var user models.User
		database.DB.First(&user, o.UserID)

		var items []models.OrderItem
		database.DB.Where("order_id = ?", o.ID).Find(&items)

		result = append(result, orderWithUser{
			Order:    o,
			Username: user.Username,
			Items:    items,
		})
	}

	if result == nil {
		result = []orderWithUser{}
	}

	response.Success(c, gin.H{"list": result, "total": len(result)})
}

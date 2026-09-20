package order

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nail_ecommerce_backend/api/customization"
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	errProductUnavailable = errors.New("product unavailable")
	errInsufficientStock  = errors.New("insufficient stock")
	errOrderNotPending    = errors.New("order is not pending")
	errStatusChanged      = errors.New("order status changed")
)

type createOrderRequest struct {
	Items []struct {
		CartID    uint `json:"cart_id"`
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	} `json:"items"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Note    string `json:"note"`
}

type normalizedItem struct {
	CartID    uint
	ProductID uint
	Quantity  int
}

func CreateOrder(c *gin.Context) {
	userID := c.GetUint("userID")
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Items) == 0 {
		response.Error(c, http.StatusBadRequest, 400, "订单商品不能为空")
		return
	}
	req.Address = strings.TrimSpace(req.Address)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Note = strings.TrimSpace(req.Note)
	if req.Address == "" || req.Phone == "" {
		response.Error(c, http.StatusBadRequest, 400, "收货地址和联系电话不能为空")
		return
	}
	if len(req.Address) > 500 || len(req.Phone) > 30 || len(req.Note) > 1000 {
		response.Error(c, http.StatusBadRequest, 400, "收货信息长度超出限制")
		return
	}

	items, err := normalizeItems(req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	order := models.Order{
		OrderNo: generateOrderNo(userID),
		UserID:  userID,
		Status:  "pending",
		Address: req.Address,
		Phone:   req.Phone,
		Note:    req.Note,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		orderItems := make([]models.OrderItem, 0, len(items))
		for _, requestedItem := range items {
			requested := requestedItem
			var cartItem models.Cart
			if requested.CartID != 0 {
				if err := tx.Where("id = ? AND user_id = ?", requested.CartID, userID).First(&cartItem).Error; err != nil {
					return errProductUnavailable
				}
				requested.ProductID = cartItem.ProductID
				requested.Quantity = cartItem.Quantity
			}
			var product models.Product
			if err := tx.Where("id = ? AND status = ?", requested.ProductID, "active").First(&product).Error; err != nil {
				return errProductUnavailable
			}
			result := tx.Model(&models.Product{}).
				Where("id = ? AND status = ? AND stock >= ?", product.ID, "active", requested.Quantity).
				UpdateColumn("stock", gorm.Expr("stock - ?", requested.Quantity))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return fmt.Errorf("%w: %s", errInsufficientStock, product.Name)
			}
			unitPrice := product.Price
			orderItem := models.OrderItem{
				ProductID: product.ID, ProductName: product.Name, ImageURL: product.ImageURL,
				Quantity: requested.Quantity, Price: product.Price, BasePrice: product.Price,
				CustomizationStatus: "not_required",
			}
			if requested.CartID != 0 && cartItem.ConfigHash != "" && cartItem.ConfigHash != "standard" {
				shape, length, finish, additionalPrice, configErr := customization.ResolveConfiguration(cartItem.ShapeCode, cartItem.LengthCode, cartItem.Finish)
				if configErr != nil {
					return configErr
				}
				orderItem.ShapeCode, orderItem.ShapeName = shape.Code, shape.Name
				orderItem.LengthCode, orderItem.LengthName = length.Code, length.Name
				orderItem.Finish = finish.Name
				orderItem.StandardSize = cartItem.StandardSize
				orderItem.CustomizationNote = cartItem.CustomizationNote
				orderItem.ReferenceImages = cartItem.ReferenceImages
				orderItem.AdditionalPrice = additionalPrice
				orderItem.CustomizationStatus = "confirmed"
				if cartItem.NailProfileID != nil {
					var profile models.NailProfile
					if err := tx.Preload("Fingers").Where("id = ? AND user_id = ?", *cartItem.NailProfileID, userID).First(&profile).Error; err != nil {
						return errors.New("size profile unavailable")
					}
					orderItem.ProfileName = profile.Name
					orderItem.NailProfileID = &profile.ID
					orderItem.SizingMethod = profile.MeasurementMethod
					orderItem.StandardSize = profile.StandardSize
					orderItem.SizeSnapshot = customization.ProfileSnapshot(profile)
				} else {
					orderItem.SizingMethod = "standard_size"
					snapshot, _ := json.Marshal(gin.H{"standard_size": cartItem.StandardSize})
					orderItem.SizeSnapshot = string(snapshot)
				}
				unitPrice += additionalPrice
				orderItem.Price = unitPrice
			}
			order.Total += unitPrice * float64(requested.Quantity)
			orderItems = append(orderItems, orderItem)
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := tx.Create(&orderItems).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.Cart{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, errProductUnavailable):
			response.Error(c, http.StatusBadRequest, 400, "商品不存在或已下架")
		case errors.Is(err, errInsufficientStock):
			response.Error(c, http.StatusConflict, 409, "商品库存不足，请刷新后重试")
		default:
			response.Error(c, http.StatusInternalServerError, 500, "创建订单失败")
		}
		return
	}

	response.SuccessWithMsg(c, "订单创建成功", gin.H{
		"order_id": order.ID, "order_no": order.OrderNo, "total": order.Total,
	})
}

func GetOrders(c *gin.Context) {
	var orders []models.Order
	if err := database.DB.Where("user_id = ?", c.GetUint("userID")).Order("id DESC").Find(&orders).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
		return
	}
	type orderWithItems struct {
		models.Order
		Items []models.OrderItem `json:"items"`
	}
	result := make([]orderWithItems, 0, len(orders))
	for _, current := range orders {
		items := make([]models.OrderItem, 0)
		if err := database.DB.Where("order_id = ?", current.ID).Order("id ASC").Find(&items).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
			return
		}
		result = append(result, orderWithItems{Order: current, Items: items})
	}
	response.Success(c, gin.H{"list": result, "total": len(result)})
}

func GetOrderDetail(c *gin.Context) {
	var order models.Order
	if err := database.DB.Where("id = ? AND user_id = ?", c.Param("id"), c.GetUint("userID")).First(&order).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "订单不存在")
		return
	}
	items := make([]models.OrderItem, 0)
	if err := database.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取订单详情失败")
		return
	}
	response.Success(c, gin.H{"order": order, "items": items})
}

func CancelOrder(c *gin.Context) {
	userID := c.GetUint("userID")
	orderID := c.Param("id")
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Order{}).
			Where("id = ? AND user_id = ? AND status = ?", orderID, userID, "pending").
			Update("status", "cancelled")
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errOrderNotPending
		}

		var items []models.OrderItem
		if err := tx.Where("order_id = ?", orderID).Find(&items).Error; err != nil {
			return err
		}
		for _, item := range items {
			if err := tx.Unscoped().Model(&models.Product{}).Where("id = ?", item.ProductID).
				UpdateColumn("stock", gorm.Expr("stock + ?", item.Quantity)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errOrderNotPending) {
			response.Error(c, http.StatusBadRequest, 400, "订单不存在或已不能取消")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, "取消订单失败")
		return
	}
	response.SuccessWithMsg(c, "订单已取消", nil)
}

func GetAllOrders(c *gin.Context) {
	page, size := orderPagination(c)
	var orders []models.Order
	var total int64
	query := database.DB.Model(&models.Order{})
	if status := c.Query("status"); status != "" && status != "all" {
		if !validOrderStatus(status) {
			response.Error(c, http.StatusBadRequest, 400, "订单状态无效")
			return
		}
		query = query.Where("orders.status = ?", status)
	}
	if keyword := strings.TrimSpace(c.Query("keyword")); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Joins("LEFT JOIN users ON users.id = orders.user_id").
			Where("orders.order_no LIKE ? OR users.username LIKE ? OR orders.phone LIKE ?", like, like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
		return
	}
	if err := query.Order("orders.id DESC").Offset((page - 1) * size).Limit(size).Find(&orders).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
		return
	}
	type orderWithUser struct {
		models.Order
		Username string             `json:"username"`
		Items    []models.OrderItem `json:"items"`
	}
	result := make([]orderWithUser, 0, len(orders))
	if len(orders) > 0 {
		orderIDs := make([]uint, 0, len(orders))
		userIDs := make([]uint, 0, len(orders))
		for _, current := range orders {
			orderIDs = append(orderIDs, current.ID)
			userIDs = append(userIDs, current.UserID)
		}
		var users []models.User
		if err := database.DB.Select("id", "username").Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
			return
		}
		usernames := make(map[uint]string, len(users))
		for _, user := range users {
			usernames[user.ID] = user.Username
		}
		var allItems []models.OrderItem
		if err := database.DB.Where("order_id IN ?", orderIDs).Order("order_id ASC, id ASC").Find(&allItems).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "获取订单失败")
			return
		}
		itemsByOrder := make(map[uint][]models.OrderItem, len(orders))
		for _, item := range allItems {
			itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], item)
		}
		for _, current := range orders {
			items := itemsByOrder[current.ID]
			if items == nil {
				items = []models.OrderItem{}
			}
			result = append(result, orderWithUser{Order: current, Username: usernames[current.UserID], Items: items})
		}
	}
	response.Success(c, gin.H{"list": result, "total": total, "page": page, "size": size})
}

func GetAdminOrderDetail(c *gin.Context) {
	var order models.Order
	if err := database.DB.First(&order, c.Param("id")).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "订单不存在")
		return
	}
	var user models.User
	_ = database.DB.Select("id", "username", "nickname", "phone", "email").First(&user, order.UserID).Error
	items := make([]models.OrderItem, 0)
	if err := database.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&items).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取订单详情失败")
		return
	}
	response.Success(c, gin.H{"order": order, "user": user, "items": items})
}

func UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || orderID == 0 {
		response.Error(c, http.StatusBadRequest, 400, "订单ID无效")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || !validOrderStatus(input.Status) {
		response.Error(c, http.StatusBadRequest, 400, "订单状态无效")
		return
	}

	var order models.Order
	if err := database.DB.First(&order, uint(orderID)).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "订单不存在")
		return
	}
	if order.Status == input.Status {
		response.SuccessWithMsg(c, "订单状态未变化", gin.H{"status": order.Status})
		return
	}
	if !allowedStatusTransition(order.Status, input.Status) {
		response.Error(c, http.StatusBadRequest, 400, "不允许的订单状态变更")
		return
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Order{}).
			Where("id = ? AND status = ?", order.ID, order.Status).
			Update("status", input.Status)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errStatusChanged
		}
		if input.Status != "cancelled" {
			return nil
		}
		var items []models.OrderItem
		if err := tx.Where("order_id = ?", order.ID).Find(&items).Error; err != nil {
			return err
		}
		for _, item := range items {
			if err := tx.Unscoped().Model(&models.Product{}).Where("id = ?", item.ProductID).
				UpdateColumn("stock", gorm.Expr("stock + ?", item.Quantity)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errStatusChanged) {
			response.Error(c, http.StatusConflict, 409, "订单状态已变化，请刷新后重试")
			return
		}
		response.Error(c, http.StatusInternalServerError, 500, "更新订单状态失败")
		return
	}
	response.SuccessWithMsg(c, "订单状态已更新", gin.H{"status": input.Status})
}

func validOrderStatus(status string) bool {
	switch status {
	case "pending", "shipped", "completed", "cancelled":
		return true
	default:
		return false
	}
}

func allowedStatusTransition(from, to string) bool {
	return (from == "pending" && (to == "shipped" || to == "cancelled")) ||
		(from == "shipped" && to == "completed")
}

func orderPagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	return page, size
}

func normalizeItems(req createOrderRequest) ([]normalizedItem, error) {
	if len(req.Items) > 100 {
		return nil, errors.New("单个订单商品种类不能超过100")
	}
	result := make([]normalizedItem, 0, len(req.Items))
	indexes := make(map[string]int, len(req.Items))
	for _, item := range req.Items {
		if (item.CartID == 0 && item.ProductID == 0) || item.Quantity <= 0 || item.Quantity > 999 {
			return nil, errors.New("订单商品或数量无效")
		}
		key := fmt.Sprintf("p:%d", item.ProductID)
		if item.CartID != 0 {
			key = fmt.Sprintf("c:%d", item.CartID)
		}
		if index, ok := indexes[key]; ok {
			if result[index].Quantity > 999-item.Quantity {
				return nil, errors.New("单件商品数量不能超过999")
			}
			result[index].Quantity += item.Quantity
			continue
		}
		indexes[key] = len(result)
		result = append(result, normalizedItem{CartID: item.CartID, ProductID: item.ProductID, Quantity: item.Quantity})
	}
	return result, nil
}

func generateOrderNo(userID uint) string {
	now := time.Now().UTC()
	return fmt.Sprintf("%s%09d%06d", now.Format("20060102150405"), now.Nanosecond(), userID%1000000)
}

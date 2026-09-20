package dashboard

import (
	"net/http"
	"strconv"
	"time"

	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
)

type TrendPoint struct {
	Date   string  `json:"date"`
	Sales  float64 `json:"sales"`
	Orders int     `json:"orders"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type TopProduct struct {
	ProductID uint    `json:"productId"`
	Name      string  `json:"name"`
	Quantity  int64   `json:"quantity"`
	Sales     float64 `json:"sales"`
}

type LowStockProduct struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Stock    int    `json:"stock"`
	ImageURL string `json:"imageUrl"`
}

func GetStats(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days != 30 {
		days = 7
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrowStart := todayStart.AddDate(0, 0, 1)
	trendStart := todayStart.AddDate(0, 0, -(days - 1))

	var productCount, userCount, orderCount, todayOrderCount, pendingOrderCount, lowStockCount int64
	if err := database.DB.Model(&models.Product{}).Where("status = ?", "active").Count(&productCount).Error; err != nil {
		internalError(c)
		return
	}
	if err := database.DB.Model(&models.User{}).Count(&userCount).Error; err != nil {
		internalError(c)
		return
	}
	if err := database.DB.Model(&models.Order{}).Count(&orderCount).Error; err != nil {
		internalError(c)
		return
	}
	if err := database.DB.Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ?", todayStart, tomorrowStart).
		Count(&todayOrderCount).Error; err != nil {
		internalError(c)
		return
	}
	if err := database.DB.Model(&models.Order{}).Where("status = ?", "pending").Count(&pendingOrderCount).Error; err != nil {
		internalError(c)
		return
	}
	if err := database.DB.Model(&models.Product{}).
		Where("status = ? AND stock <= ?", "active", 10).
		Count(&lowStockCount).Error; err != nil {
		internalError(c)
		return
	}

	var todaySales float64
	if err := database.DB.Model(&models.Order{}).
		Where("created_at >= ? AND created_at < ? AND status <> ?", todayStart, tomorrowStart, "cancelled").
		Select("COALESCE(SUM(total), 0)").Scan(&todaySales).Error; err != nil {
		internalError(c)
		return
	}

	var recentOrders []models.Order
	if err := database.DB.Select("created_at", "total", "status").
		Where("created_at >= ? AND created_at < ? AND status <> ?", trendStart, tomorrowStart, "cancelled").
		Find(&recentOrders).Error; err != nil {
		internalError(c)
		return
	}
	trendIndexByDate := make(map[string]int, days)
	trend := make([]TrendPoint, 0, days)
	for i := 0; i < days; i++ {
		date := trendStart.AddDate(0, 0, i).Format("2006-01-02")
		trend = append(trend, TrendPoint{Date: date})
		trendIndexByDate[date] = len(trend) - 1
	}
	for _, order := range recentOrders {
		date := order.CreatedAt.In(now.Location()).Format("2006-01-02")
		if index, ok := trendIndexByDate[date]; ok {
			trend[index].Sales += order.Total
			trend[index].Orders++
		}
	}

	var rawStatuses []StatusCount
	if err := database.DB.Model(&models.Order{}).
		Select("status, COUNT(*) AS count").
		Group("status").
		Scan(&rawStatuses).Error; err != nil {
		internalError(c)
		return
	}
	statusMap := make(map[string]int64, len(rawStatuses))
	for _, item := range rawStatuses {
		statusMap[item.Status] = item.Count
	}
	statuses := []StatusCount{
		{Status: "pending", Count: statusMap["pending"]},
		{Status: "shipped", Count: statusMap["shipped"]},
		{Status: "completed", Count: statusMap["completed"]},
		{Status: "cancelled", Count: statusMap["cancelled"]},
	}

	topProducts := make([]TopProduct, 0)
	if err := database.DB.Table("order_items").
		Select("order_items.product_id, COALESCE(MAX(NULLIF(order_items.product_name, '')), MAX(products.name), '已删除商品') AS name, SUM(order_items.quantity) AS quantity, SUM(order_items.quantity * order_items.price) AS sales").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Joins("LEFT JOIN products ON products.id = order_items.product_id").
		Where("orders.status <> ?", "cancelled").
		Group("order_items.product_id").
		Order("quantity DESC, sales DESC").
		Limit(5).
		Scan(&topProducts).Error; err != nil {
		internalError(c)
		return
	}

	lowStockProducts := make([]LowStockProduct, 0)
	if err := database.DB.Model(&models.Product{}).
		Select("id, name, stock, image_url").
		Where("status = ? AND stock <= ?", "active", 10).
		Order("stock ASC, id DESC").
		Limit(8).
		Scan(&lowStockProducts).Error; err != nil {
		internalError(c)
		return
	}

	response.Success(c, gin.H{
		"productCount":       productCount,
		"userCount":          userCount,
		"orderCount":         orderCount,
		"todayOrderCount":    todayOrderCount,
		"todaySales":         todaySales,
		"pendingOrderCount":  pendingOrderCount,
		"lowStockCount":      lowStockCount,
		"days":               days,
		"trend":              trend,
		"statusDistribution": statuses,
		"topProducts":        topProducts,
		"lowStockProducts":   lowStockProducts,
	})
}

func internalError(c *gin.Context) {
	response.Error(c, http.StatusInternalServerError, 500, "获取数据分析失败")
}

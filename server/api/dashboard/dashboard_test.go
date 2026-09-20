package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestGetStatsBuildsDashboardAnalytics(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:dashboard?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Product{}, &models.Order{}, &models.OrderItem{}); err != nil {
		t.Fatal(err)
	}
	database.DB = db
	gin.SetMode(gin.TestMode)

	user := models.User{Username: "analytics-user", Password: "hash", Enabled: true}
	product := models.Product{Name: "Popular Nails", Price: 50, Stock: 4, Status: "active"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	today := models.Order{Model: gorm.Model{CreatedAt: now}, OrderNo: "TODAY", UserID: user.ID, Total: 100, Status: "pending"}
	cancelled := models.Order{Model: gorm.Model{CreatedAt: now}, OrderNo: "CANCELLED", UserID: user.ID, Total: 50, Status: "cancelled"}
	yesterday := models.Order{Model: gorm.Model{CreatedAt: now.AddDate(0, 0, -1)}, OrderNo: "YESTERDAY", UserID: user.ID, Total: 80, Status: "shipped"}
	for _, order := range []*models.Order{&today, &cancelled, &yesterday} {
		if err := db.Create(order).Error; err != nil {
			t.Fatal(err)
		}
	}
	items := []models.OrderItem{
		{OrderID: today.ID, ProductID: product.ID, ProductName: product.Name, Quantity: 2, Price: 50},
		{OrderID: cancelled.ID, ProductID: product.ID, ProductName: product.Name, Quantity: 1, Price: 50},
		{OrderID: yesterday.ID, ProductID: product.ID, ProductName: product.Name, Quantity: 4, Price: 20},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/admin/dashboard?days=7", nil)
	GetStats(context)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	var body struct {
		Data struct {
			TodaySales        float64      `json:"todaySales"`
			TodayOrderCount   int64        `json:"todayOrderCount"`
			PendingOrderCount int64        `json:"pendingOrderCount"`
			LowStockCount     int64        `json:"lowStockCount"`
			Trend             []TrendPoint `json:"trend"`
			TopProducts       []TopProduct `json:"topProducts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.TodaySales != 100 || body.Data.TodayOrderCount != 2 {
		t.Fatalf("unexpected daily summary: %+v", body.Data)
	}
	if body.Data.PendingOrderCount != 1 || body.Data.LowStockCount != 1 {
		t.Fatalf("unexpected alert counts: %+v", body.Data)
	}
	if len(body.Data.Trend) != 7 {
		t.Fatalf("expected 7 trend points, got %d", len(body.Data.Trend))
	}
	if len(body.Data.TopProducts) != 1 || body.Data.TopProducts[0].Quantity != 6 || body.Data.TopProducts[0].Sales != 180 {
		t.Fatalf("cancelled orders must be excluded from ranking: %+v", body.Data.TopProducts)
	}
}

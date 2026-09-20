package order

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupOrderTestDB(t *testing.T) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql database: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.User{}, &models.Product{}, &models.NailProfile{}, &models.NailProfileFinger{}, &models.Cart{}, &models.Order{}, &models.OrderItem{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	database.DB = db
	gin.SetMode(gin.TestMode)
}

func TestCustomizedCartOrderSnapshotsConfigurationAndCanShipWithoutReview(t *testing.T) {
	setupOrderTestDB(t)
	user := models.User{Username: "custom-user", Password: "hash", Enabled: true}
	product := models.Product{Name: "Custom Nails", Price: 100, Stock: 3, Status: "active"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	profile := models.NailProfile{
		UserID: user.ID, Name: "My Size", MeasurementMethod: "soft_tape", ReviewStatus: "pending",
		Fingers: []models.NailProfileFinger{
			{Hand: "left", Finger: "thumb", WidthTenthsMM: 150},
			{Hand: "left", Finger: "index", WidthTenthsMM: 110},
			{Hand: "left", Finger: "middle", WidthTenthsMM: 120},
			{Hand: "left", Finger: "ring", WidthTenthsMM: 105},
			{Hand: "left", Finger: "pinky", WidthTenthsMM: 80},
			{Hand: "right", Finger: "thumb", WidthTenthsMM: 151},
			{Hand: "right", Finger: "index", WidthTenthsMM: 111},
			{Hand: "right", Finger: "middle", WidthTenthsMM: 121},
			{Hand: "right", Finger: "ring", WidthTenthsMM: 106},
			{Hand: "right", Finger: "pinky", WidthTenthsMM: 81},
		},
	}
	if err := database.DB.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	cartItem := models.Cart{
		UserID: user.ID, ProductID: product.ID, Quantity: 1, NailProfileID: &profile.ID,
		ShapeCode: "almond", LengthCode: "long", Finish: "glossy",
		CustomizationNote: "keep gold line", ReferenceImages: "[]",
		AdditionalPrice: 999, ConfigHash: "custom-one",
	}
	if err := database.DB.Create(&cartItem).Error; err != nil {
		t.Fatal(err)
	}

	body := map[string]interface{}{
		"items":   []map[string]interface{}{{"cart_id": cartItem.ID, "product_id": product.ID, "quantity": 1}},
		"address": "Shanghai", "phone": "13800000000",
	}
	created := performOrderRequest(t, http.MethodPost, "/api/order", body, user.ID, CreateOrder)
	if created.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", created.Code, created.Body.String())
	}
	var order models.Order
	if err := database.DB.First(&order).Error; err != nil {
		t.Fatal(err)
	}
	if order.Total != 120 {
		t.Fatalf("expected server-calculated total 120, got %.2f", order.Total)
	}
	var item models.OrderItem
	if err := database.DB.First(&item).Error; err != nil {
		t.Fatal(err)
	}
	if item.ShapeName != "杏仁形" || item.LengthName != "长款" || item.AdditionalPrice != 20 {
		t.Fatalf("unexpected customization snapshot: %+v", item)
	}
	if item.CustomizationStatus != "confirmed" || item.NailProfileID == nil {
		t.Fatalf("expected user-confirmed linked profile, got %+v", item)
	}
	shipped := performAdminStatusUpdate(t, order.ID, "shipped")
	if shipped.Code != http.StatusOK {
		t.Fatalf("expected shipping success without review, got %d: %s", shipped.Code, shipped.Body.String())
	}
}

func performAdminStatusUpdate(t *testing.T, orderID uint, status string) *httptest.ResponseRecorder {
	t.Helper()
	path := fmt.Sprintf("/api/admin/orders/%d/status", orderID)
	return performOrderRequest(t, http.MethodPut, path, map[string]string{"status": status}, 1, func(c *gin.Context) {
		c.Params = gin.Params{{Key: "id", Value: fmt.Sprint(orderID)}}
		UpdateOrderStatus(c)
	})
}

func performOrderRequest(t *testing.T, method, path string, body interface{}, userID uint, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatalf("encode request: %v", err)
		}
	}
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(method, path, &payload)
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("userID", userID)
	handler(context)
	return recorder
}

func TestCreateOrderRejectsNegativeQuantityWithoutChangingStock(t *testing.T) {
	setupOrderTestDB(t)
	product := models.Product{Name: "Pink Nails", Price: 19.9, Stock: 5, Status: "active"}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}

	body := map[string]interface{}{
		"items":   []map[string]interface{}{{"product_id": product.ID, "quantity": -1}},
		"address": "Shanghai", "phone": "13800000000",
	}
	response := performOrderRequest(t, http.MethodPost, "/api/order", body, 1, CreateOrder)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", response.Code, response.Body.String())
	}
	var refreshed models.Product
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 5 {
		t.Fatalf("stock changed after invalid order: %d", refreshed.Stock)
	}
}

func TestCreateAndCancelOrderMaintainsInventoryExactlyOnce(t *testing.T) {
	setupOrderTestDB(t)
	product := models.Product{Name: "Rose Nails", ImageURL: "/uploads/rose.png", Price: 25, Stock: 5, Status: "active"}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&models.Cart{UserID: 7, ProductID: product.ID, Quantity: 3}).Error; err != nil {
		t.Fatal(err)
	}

	body := map[string]interface{}{
		"items": []map[string]interface{}{
			{"product_id": product.ID, "quantity": 1},
			{"product_id": product.ID, "quantity": 2},
		},
		"address": "Pudong, Shanghai", "phone": "13800000000", "note": "Leave at reception",
	}
	created := performOrderRequest(t, http.MethodPost, "/api/order", body, 7, CreateOrder)
	if created.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", created.Code, created.Body.String())
	}

	var savedOrder models.Order
	if err := database.DB.First(&savedOrder).Error; err != nil {
		t.Fatal(err)
	}
	if savedOrder.Address != "Pudong, Shanghai" || savedOrder.Phone != "13800000000" || savedOrder.Note != "Leave at reception" {
		t.Fatalf("shipping data was not persisted: %+v", savedOrder)
	}
	var savedItem models.OrderItem
	if err := database.DB.First(&savedItem).Error; err != nil {
		t.Fatal(err)
	}
	if savedItem.Quantity != 3 || savedItem.ProductName != product.Name || savedItem.ImageURL != product.ImageURL {
		t.Fatalf("invalid order snapshot: %+v", savedItem)
	}
	var refreshed models.Product
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 2 {
		t.Fatalf("expected stock 2, got %d", refreshed.Stock)
	}
	var cartCount int64
	database.DB.Model(&models.Cart{}).Where("user_id = ?", 7).Count(&cartCount)
	if cartCount != 0 {
		t.Fatalf("cart was not cleared")
	}

	path := fmt.Sprintf("/api/order/%d/cancel", savedOrder.ID)
	cancelled := performOrderRequest(t, http.MethodPut, path, nil, 7, func(c *gin.Context) {
		c.Params = gin.Params{{Key: "id", Value: fmt.Sprint(savedOrder.ID)}}
		CancelOrder(c)
	})
	if cancelled.Code != http.StatusOK {
		t.Fatalf("expected successful cancellation, got %d: %s", cancelled.Code, cancelled.Body.String())
	}
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 5 {
		t.Fatalf("expected restored stock 5, got %d", refreshed.Stock)
	}

	secondCancel := performOrderRequest(t, http.MethodPut, path, nil, 7, func(c *gin.Context) {
		c.Params = gin.Params{{Key: "id", Value: fmt.Sprint(savedOrder.ID)}}
		CancelOrder(c)
	})
	if secondCancel.Code != http.StatusBadRequest {
		t.Fatalf("expected second cancellation to fail, got %d", secondCancel.Code)
	}
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 5 {
		t.Fatalf("stock restored more than once: %d", refreshed.Stock)
	}
}

func TestAdminCancellationRestoresStockOnlyOnce(t *testing.T) {
	setupOrderTestDB(t)
	product := models.Product{Name: "Nude Nails", Price: 30, Stock: 3, Status: "active"}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	order := models.Order{OrderNo: "TEST-CANCEL", UserID: 8, Total: 60, Status: "pending", Address: "Shanghai", Phone: "13800000000"}
	if err := database.DB.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&models.OrderItem{OrderID: order.ID, ProductID: product.ID, ProductName: product.Name, Quantity: 2, Price: product.Price}).Error; err != nil {
		t.Fatal(err)
	}

	response := performAdminStatusUpdate(t, order.ID, "cancelled")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	var refreshed models.Product
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 5 {
		t.Fatalf("expected restored stock 5, got %d", refreshed.Stock)
	}

	response = performAdminStatusUpdate(t, order.ID, "cancelled")
	if response.Code != http.StatusOK {
		t.Fatalf("idempotent status update should succeed, got %d", response.Code)
	}
	database.DB.First(&refreshed, product.ID)
	if refreshed.Stock != 5 {
		t.Fatalf("stock was restored twice: %d", refreshed.Stock)
	}
}

func TestAdminOrderStatusFlowCannotGoBackwards(t *testing.T) {
	setupOrderTestDB(t)
	product := models.Product{Name: "Blue Nails", Price: 20, Stock: 3, Status: "active"}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	order := models.Order{OrderNo: "TEST-SHIP", UserID: 9, Total: 40, Status: "pending", Address: "Shanghai", Phone: "13800000000"}
	if err := database.DB.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&models.OrderItem{OrderID: order.ID, ProductID: product.ID, Quantity: 2, Price: product.Price}).Error; err != nil {
		t.Fatal(err)
	}

	if response := performAdminStatusUpdate(t, order.ID, "shipped"); response.Code != http.StatusOK {
		t.Fatalf("ship order: %d %s", response.Code, response.Body.String())
	}
	if response := performAdminStatusUpdate(t, order.ID, "cancelled"); response.Code != http.StatusBadRequest {
		t.Fatalf("shipped order must not be cancelled, got %d", response.Code)
	}
	if response := performAdminStatusUpdate(t, order.ID, "completed"); response.Code != http.StatusOK {
		t.Fatalf("complete order: %d %s", response.Code, response.Body.String())
	}

	var refreshedOrder models.Order
	database.DB.First(&refreshedOrder, order.ID)
	if refreshedOrder.Status != "completed" {
		t.Fatalf("expected completed status, got %s", refreshedOrder.Status)
	}
	var refreshedProduct models.Product
	database.DB.First(&refreshedProduct, product.ID)
	if refreshedProduct.Stock != 3 {
		t.Fatalf("shipping flow unexpectedly changed stock: %d", refreshedProduct.Stock)
	}
}

func TestGetAllOrdersSupportsKeywordAndStatusFilters(t *testing.T) {
	setupOrderTestDB(t)
	user := models.User{Username: "buyer-one", Password: "hash", Enabled: true, Role: "user"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	order := models.Order{OrderNo: "ORDER-SEARCH-001", UserID: user.ID, Total: 88, Status: "pending", Address: "Shanghai", Phone: "13900000000"}
	if err := database.DB.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&models.OrderItem{OrderID: order.ID, ProductID: 1, ProductName: "Search Nails", Quantity: 1, Price: 88}).Error; err != nil {
		t.Fatal(err)
	}

	matched := performOrderRequest(t, http.MethodGet, "/api/admin/orders?page=1&size=10&status=pending&keyword=buyer-one", nil, 1, GetAllOrders)
	if matched.Code != http.StatusOK {
		t.Fatalf("expected filtered list success, got %d: %s", matched.Code, matched.Body.String())
	}
	var matchedBody struct {
		Data struct {
			Total int `json:"total"`
			List  []struct {
				OrderNo string             `json:"OrderNo"`
				Items   []models.OrderItem `json:"items"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(matched.Body.Bytes(), &matchedBody); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if matchedBody.Data.Total != 1 || len(matchedBody.Data.List) != 1 || len(matchedBody.Data.List[0].Items) != 1 {
		t.Fatalf("unexpected filtered result: %s", matched.Body.String())
	}

	unmatched := performOrderRequest(t, http.MethodGet, "/api/admin/orders?status=completed", nil, 1, GetAllOrders)
	if unmatched.Code != http.StatusOK {
		t.Fatalf("expected empty filter success, got %d", unmatched.Code)
	}
	var unmatchedBody struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal(unmatched.Body.Bytes(), &unmatchedBody); err != nil {
		t.Fatalf("decode empty response: %v", err)
	}
	if unmatchedBody.Data.Total != 0 {
		t.Fatalf("expected zero completed orders, got %d", unmatchedBody.Data.Total)
	}
}

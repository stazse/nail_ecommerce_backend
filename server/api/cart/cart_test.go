package cart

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

func setupCartTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Product{}, &models.NailProfile{}, &models.NailProfileFinger{}, &models.Cart{}); err != nil {
		t.Fatal(err)
	}
	database.DB = db
	gin.SetMode(gin.TestMode)
}

func cartRequest(t *testing.T, method, path string, body interface{}, userID uint, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatal(err)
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

func TestSameProductWithDifferentCustomizationCreatesSeparateCartItems(t *testing.T) {
	setupCartTestDB(t)
	user := models.User{Username: "cart-user", Password: "hash", Enabled: true}
	product := models.Product{Name: "Nail Design", Price: 80, Stock: 10, Status: "active"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}

	base := map[string]interface{}{
		"product_id": product.ID, "quantity": 1, "standard_size": "M",
		"shape_code": "almond", "finish": "glossy", "reference_images": []string{},
	}
	short := make(map[string]interface{}, len(base)+1)
	long := make(map[string]interface{}, len(base)+1)
	for key, value := range base {
		short[key] = value
		long[key] = value
	}
	short["length_code"] = "short"
	long["length_code"] = "long"
	for _, body := range []map[string]interface{}{short, long} {
		response := cartRequest(t, http.MethodPost, "/api/cart", body, user.ID, AddToCart)
		if response.Code != http.StatusOK {
			t.Fatalf("expected add success, got %d: %s", response.Code, response.Body.String())
		}
	}
	var items []models.Cart
	if err := database.DB.Order("id").Find(&items).Error; err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected two independent cart rows, got %d", len(items))
	}
	if items[0].ConfigHash == items[1].ConfigHash {
		t.Fatal("different lengths must produce different configuration hashes")
	}
	response := cartRequest(t, http.MethodGet, "/api/cart", nil, user.ID, GetCart)
	if response.Code != http.StatusOK {
		t.Fatalf("expected cart response, got %d: %s", response.Code, response.Body.String())
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"length_name":"长款"`)) ||
		!bytes.Contains(response.Body.Bytes(), []byte(`"price":100`)) {
		t.Fatalf("expected resolved names and server price, got %s", response.Body.String())
	}
}

func TestRemoveFromCartPhysicallyDeletesLegacySoftDeletedRow(t *testing.T) {
	setupCartTestDB(t)
	product := models.Product{Name: "Temporary Cart Item", Price: 50, Stock: 3, Status: "active"}
	if err := database.DB.Create(&product).Error; err != nil {
		t.Fatal(err)
	}
	item := models.Cart{UserID: 7, ProductID: product.ID, Quantity: 1, ConfigHash: "legacy"}
	if err := database.DB.Create(&item).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.DB.Delete(&item).Error; err != nil {
		t.Fatal(err)
	}

	listed := cartRequest(t, http.MethodGet, "/api/cart", nil, 7, GetCart)
	if listed.Code != http.StatusOK || !bytes.Contains(listed.Body.Bytes(), []byte(`"items":[]`)) {
		t.Fatalf("soft-deleted legacy row must not be listed: %d %s", listed.Code, listed.Body.String())
	}

	removed := cartRequest(t, http.MethodDelete, "/api/cart/1", nil, 7, func(c *gin.Context) {
		c.Params = gin.Params{{Key: "id", Value: fmt.Sprint(item.ID)}}
		RemoveFromCart(c)
	})
	if removed.Code != http.StatusOK {
		t.Fatalf("expected physical cleanup success, got %d: %s", removed.Code, removed.Body.String())
	}
	var count int64
	if err := database.DB.Unscoped().Model(&models.Cart{}).Where("id = ?", item.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected cart row to be physically removed, found %d", count)
	}

	removedAgain := cartRequest(t, http.MethodDelete, "/api/cart/1", nil, 7, func(c *gin.Context) {
		c.Params = gin.Params{{Key: "id", Value: fmt.Sprint(item.ID)}}
		RemoveFromCart(c)
	})
	if removedAgain.Code != http.StatusOK {
		t.Fatalf("deleting an already missing cart item should be idempotent, got %d: %s", removedAgain.Code, removedAgain.Body.String())
	}
}

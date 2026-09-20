package cart

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"nail_ecommerce_backend/api/customization"
	"nail_ecommerce_backend/api/response"
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type customizationInput struct {
	NailProfileID     *uint    `json:"nail_profile_id"`
	StandardSize      string   `json:"standard_size"`
	ShapeCode         string   `json:"shape_code"`
	LengthCode        string   `json:"length_code"`
	Finish            string   `json:"finish"`
	CustomizationNote string   `json:"customization_note"`
	ReferenceImages   []string `json:"reference_images"`
}

type resolvedCustomization struct {
	NailProfileID     *uint
	StandardSize      string
	ShapeCode         string
	LengthCode        string
	Finish            string
	CustomizationNote string
	ReferenceImages   string
	AdditionalPrice   float64
	ConfigHash        string
}

type cartItemResponse struct {
	ID                uint     `json:"id"`
	ProductID         uint     `json:"product_id"`
	Name              string   `json:"name"`
	ImageURL          string   `json:"image_url"`
	BasePrice         float64  `json:"base_price"`
	Price             float64  `json:"price"`
	Quantity          int      `json:"quantity"`
	Stock             int      `json:"stock"`
	Status            string   `json:"status"`
	NailProfileID     *uint    `json:"nail_profile_id"`
	ProfileName       string   `json:"profile_name"`
	StandardSize      string   `json:"standard_size"`
	ShapeCode         string   `json:"shape_code"`
	ShapeName         string   `json:"shape_name"`
	LengthCode        string   `json:"length_code"`
	LengthName        string   `json:"length_name"`
	Finish            string   `json:"finish"`
	FinishName        string   `json:"finish_name"`
	CustomizationNote string   `json:"customization_note"`
	ReferenceImages   []string `json:"reference_images"`
	AdditionalPrice   float64  `json:"additional_price"`
	IsCustomized      bool     `json:"is_customized"`
}

func GetCart(c *gin.Context) {
	type cartRow struct {
		ID                uint
		ProductID         uint
		Name              string
		ImageURL          string
		BasePrice         float64
		Quantity          int
		Stock             int
		Status            string
		NailProfileID     *uint
		ProfileName       string
		StandardSize      string
		ShapeCode         string
		LengthCode        string
		Finish            string
		CustomizationNote string
		ReferenceImages   string
		AdditionalPrice   float64
		ConfigHash        string
	}
	rows := make([]cartRow, 0)
	err := database.DB.Table("carts").
		Select("carts.id, carts.product_id, carts.quantity, carts.nail_profile_id, carts.standard_size, carts.shape_code, carts.length_code, carts.finish, carts.customization_note, carts.reference_images, carts.additional_price, carts.config_hash, products.name, products.image_url, products.price AS base_price, products.stock, products.status, COALESCE(nail_profiles.name, '') AS profile_name").
		Joins("JOIN products ON products.id = carts.product_id").
		Joins("LEFT JOIN nail_profiles ON nail_profiles.id = carts.nail_profile_id").
		Where("carts.user_id = ? AND carts.deleted_at IS NULL AND products.deleted_at IS NULL", c.GetUint("userID")).
		Order("carts.id DESC").Scan(&rows).Error
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取购物车失败")
		return
	}
	items := make([]cartItemResponse, 0, len(rows))
	for _, row := range rows {
		shape, _ := customization.ResolveOption(customization.ShapeOptions, row.ShapeCode)
		length, _ := customization.ResolveOption(customization.LengthOptions, row.LengthCode)
		finish, _ := customization.ResolveOption(customization.FinishOptions, row.Finish)
		references := make([]string, 0)
		_ = json.Unmarshal([]byte(row.ReferenceImages), &references)
		items = append(items, cartItemResponse{
			ID: row.ID, ProductID: row.ProductID, Name: row.Name, ImageURL: row.ImageURL,
			BasePrice: row.BasePrice, Price: row.BasePrice + row.AdditionalPrice,
			Quantity: row.Quantity, Stock: row.Stock, Status: row.Status,
			NailProfileID: row.NailProfileID, ProfileName: row.ProfileName, StandardSize: row.StandardSize,
			ShapeCode: row.ShapeCode, ShapeName: shape.Name, LengthCode: row.LengthCode, LengthName: length.Name,
			Finish: row.Finish, FinishName: finish.Name, CustomizationNote: row.CustomizationNote,
			ReferenceImages: references, AdditionalPrice: row.AdditionalPrice,
			IsCustomized: row.ConfigHash != "" && row.ConfigHash != "standard",
		})
	}
	response.Success(c, gin.H{"items": items})
}

func AddToCart(c *gin.Context) {
	userID := c.GetUint("userID")
	var req struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
		customizationInput
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ProductID == 0 || req.Quantity <= 0 {
		response.Error(c, http.StatusBadRequest, 400, "商品和数量必须有效")
		return
	}
	var product models.Product
	if err := database.DB.Where("id = ? AND status = ?", req.ProductID, "active").First(&product).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "商品不存在或已下架")
		return
	}
	resolved, err := resolveCustomization(userID, req.customizationInput)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	var existing models.Cart
	err = database.DB.Where("user_id = ? AND product_id = ? AND config_hash = ?", userID, req.ProductID, resolved.ConfigHash).First(&existing).Error
	quantity := req.Quantity
	if err == nil {
		quantity += existing.Quantity
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, http.StatusInternalServerError, 500, "读取购物车失败")
		return
	}
	if quantity > product.Stock {
		response.Error(c, http.StatusBadRequest, 400, "加入数量超过商品库存")
		return
	}
	if existing.ID != 0 {
		if err := database.DB.Model(&existing).Update("quantity", quantity).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "更新购物车失败")
			return
		}
		response.SuccessWithMsg(c, "已更新相同定制配置的数量", nil)
		return
	}
	item := models.Cart{
		UserID: userID, ProductID: req.ProductID, Quantity: req.Quantity,
		NailProfileID: resolved.NailProfileID, StandardSize: resolved.StandardSize,
		ShapeCode: resolved.ShapeCode, LengthCode: resolved.LengthCode, Finish: resolved.Finish,
		CustomizationNote: resolved.CustomizationNote, ReferenceImages: resolved.ReferenceImages,
		AdditionalPrice: resolved.AdditionalPrice, ConfigHash: resolved.ConfigHash,
	}
	if err := database.DB.Create(&item).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "添加购物车失败")
		return
	}
	response.SuccessWithMsg(c, "已添加到购物车", gin.H{"cart_id": item.ID})
}

func UpdateCartItem(c *gin.Context) {
	userID := c.GetUint("userID")
	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	var item models.Cart
	if err := database.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "购物车项不存在")
		return
	}
	if req.Quantity <= 0 {
		if err := database.DB.Unscoped().Delete(&item).Error; err != nil {
			response.Error(c, http.StatusInternalServerError, 500, "移除购物车商品失败")
			return
		}
		response.SuccessWithMsg(c, "已移除该商品", nil)
		return
	}
	var product models.Product
	if err := database.DB.Where("id = ? AND status = ?", item.ProductID, "active").First(&product).Error; err != nil {
		response.Error(c, http.StatusBadRequest, 400, "商品不存在或已下架")
		return
	}
	if req.Quantity > product.Stock {
		response.Error(c, http.StatusBadRequest, 400, "购买数量超过商品库存")
		return
	}
	if err := database.DB.Model(&item).Update("quantity", req.Quantity).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新购物车失败")
		return
	}
	response.SuccessWithMsg(c, "已更新数量", nil)
}

func UpdateCartCustomization(c *gin.Context) {
	userID := c.GetUint("userID")
	var item models.Cart
	if err := database.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		response.Error(c, http.StatusNotFound, 404, "购物车项不存在")
		return
	}
	var input customizationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	resolved, err := resolveCustomization(userID, input)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	var duplicate int64
	if err := database.DB.Model(&models.Cart{}).
		Where("user_id = ? AND product_id = ? AND config_hash = ? AND id <> ?", userID, item.ProductID, resolved.ConfigHash, item.ID).
		Count(&duplicate).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新定制配置失败")
		return
	}
	if duplicate > 0 {
		response.Error(c, http.StatusConflict, 409, "购物车中已有完全相同的配置")
		return
	}
	updates := map[string]interface{}{
		"nail_profile_id": resolved.NailProfileID, "standard_size": resolved.StandardSize,
		"shape_code": resolved.ShapeCode, "length_code": resolved.LengthCode, "finish": resolved.Finish,
		"customization_note": resolved.CustomizationNote, "reference_images": resolved.ReferenceImages,
		"additional_price": resolved.AdditionalPrice, "config_hash": resolved.ConfigHash,
	}
	if err := database.DB.Model(&item).Updates(updates).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新定制配置失败")
		return
	}
	response.SuccessWithMsg(c, "定制配置已更新", nil)
}

func RemoveFromCart(c *gin.Context) {
	result := database.DB.Unscoped().Where("id = ? AND user_id = ?", c.Param("id"), c.GetUint("userID")).Delete(&models.Cart{})
	if result.Error != nil {
		response.Error(c, http.StatusInternalServerError, 500, "移除购物车商品失败")
		return
	}
	response.SuccessWithMsg(c, "已移除", nil)
}

func ClearCart(c *gin.Context) {
	if err := database.DB.Unscoped().Where("user_id = ?", c.GetUint("userID")).Delete(&models.Cart{}).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "清空购物车失败")
		return
	}
	response.SuccessWithMsg(c, "购物车已清空", nil)
}

func resolveCustomization(userID uint, input customizationInput) (resolvedCustomization, error) {
	input.StandardSize = strings.ToUpper(strings.TrimSpace(input.StandardSize))
	input.ShapeCode = strings.TrimSpace(input.ShapeCode)
	input.LengthCode = strings.TrimSpace(input.LengthCode)
	input.Finish = strings.TrimSpace(input.Finish)
	input.CustomizationNote = strings.TrimSpace(input.CustomizationNote)
	if input.NailProfileID == nil && input.StandardSize == "" && input.ShapeCode == "" && input.LengthCode == "" {
		return resolvedCustomization{ConfigHash: "standard", ReferenceImages: "[]"}, nil
	}
	if len([]rune(input.CustomizationNote)) > 1000 {
		return resolvedCustomization{}, errors.New("定制说明不能超过1000个字符")
	}
	if len(input.ReferenceImages) > 5 {
		return resolvedCustomization{}, errors.New("参考图片最多上传5张")
	}
	for _, image := range input.ReferenceImages {
		if !strings.HasPrefix(image, "/uploads/references/") {
			return resolvedCustomization{}, errors.New("参考图片地址无效")
		}
	}
	if input.NailProfileID != nil && input.StandardSize != "" {
		return resolvedCustomization{}, errors.New("尺寸档案和标准尺码只能选择一种")
	}
	if input.NailProfileID == nil {
		if !map[string]bool{"XS": true, "S": true, "M": true, "L": true}[input.StandardSize] {
			return resolvedCustomization{}, errors.New("请选择尺寸档案或有效的标准尺码")
		}
	} else {
		var count int64
		if err := database.DB.Model(&models.NailProfile{}).Where("id = ? AND user_id = ?", *input.NailProfileID, userID).Count(&count).Error; err != nil || count != 1 {
			return resolvedCustomization{}, errors.New("尺寸档案不存在")
		}
	}
	_, _, _, additionalPrice, err := customization.ResolveConfiguration(input.ShapeCode, input.LengthCode, input.Finish)
	if err != nil {
		return resolvedCustomization{}, err
	}
	if input.Finish == "" {
		input.Finish = "glossy"
	}
	referenceJSON, _ := json.Marshal(input.ReferenceImages)
	canonical, _ := json.Marshal(struct {
		ProfileID  *uint    `json:"profile_id"`
		Size       string   `json:"size"`
		Shape      string   `json:"shape"`
		Length     string   `json:"length"`
		Finish     string   `json:"finish"`
		Note       string   `json:"note"`
		References []string `json:"references"`
	}{input.NailProfileID, input.StandardSize, input.ShapeCode, input.LengthCode, input.Finish, input.CustomizationNote, input.ReferenceImages})
	sum := sha256.Sum256(canonical)
	return resolvedCustomization{
		NailProfileID: input.NailProfileID, StandardSize: input.StandardSize,
		ShapeCode: input.ShapeCode, LengthCode: input.LengthCode, Finish: input.Finish,
		CustomizationNote: input.CustomizationNote, ReferenceImages: string(referenceJSON),
		AdditionalPrice: additionalPrice, ConfigHash: hex.EncodeToString(sum[:]),
	}, nil
}

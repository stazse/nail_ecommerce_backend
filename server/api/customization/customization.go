package customization

import (
	"encoding/json"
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

type Option struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	AdditionalPrice float64 `json:"additional_price"`
}

var ShapeOptions = []Option{
	{Code: "squoval", Name: "方圆形", Description: "自然耐看，适合日常", AdditionalPrice: 0},
	{Code: "almond", Name: "杏仁形", Description: "柔和修长，显手纤细", AdditionalPrice: 0},
	{Code: "oval", Name: "椭圆形", Description: "圆润优雅", AdditionalPrice: 0},
	{Code: "square", Name: "方形", Description: "利落现代", AdditionalPrice: 0},
	{Code: "coffin", Name: "棺材形", Description: "造型感更强", AdditionalPrice: 10},
	{Code: "stiletto", Name: "尖形", Description: "个性突出", AdditionalPrice: 15},
}

var LengthOptions = []Option{
	{Code: "short", Name: "短款", Description: "日常、打字更方便", AdditionalPrice: 0},
	{Code: "medium", Name: "中款", Description: "日常与造型平衡", AdditionalPrice: 10},
	{Code: "long", Name: "长款", Description: "造型感明显", AdditionalPrice: 20},
	{Code: "extra_long", Name: "加长款", Description: "适合强调设计", AdditionalPrice: 30},
}

var FinishOptions = []Option{
	{Code: "glossy", Name: "亮面", Description: "清透高光", AdditionalPrice: 0},
	{Code: "matte", Name: "哑光", Description: "柔雾质感", AdditionalPrice: 5},
}

type fingerInput struct {
	Hand          string `json:"hand"`
	Finger        string `json:"finger"`
	WidthTenthsMM int    `json:"width_tenths_mm"`
}

type profileInput struct {
	Name              string        `json:"name"`
	MeasurementMethod string        `json:"measurement_method"`
	StandardSize      string        `json:"standard_size"`
	IsDefault         bool          `json:"is_default"`
	Fingers           []fingerInput `json:"fingers"`
}

type profileResponse struct {
	ID                uint                       `json:"id"`
	Name              string                     `json:"name"`
	MeasurementMethod string                     `json:"measurement_method"`
	StandardSize      string                     `json:"standard_size"`
	ReviewStatus      string                     `json:"review_status"`
	ReviewNote        string                     `json:"review_note"`
	IsDefault         bool                       `json:"is_default"`
	Fingers           []models.NailProfileFinger `json:"fingers"`
	Images            []models.NailProfileImage  `json:"images"`
	CreatedAt         time.Time                  `json:"created_at"`
}

func GetOptions(c *gin.Context) {
	response.Success(c, gin.H{
		"shapes": ShapeOptions, "lengths": LengthOptions, "finishes": FinishOptions,
	})
}

func GetProfiles(c *gin.Context) {
	var profiles []models.NailProfile
	if err := database.DB.Preload("Fingers").Preload("Images").
		Where("user_id = ?", c.GetUint("userID")).
		Order("is_default DESC, id DESC").Find(&profiles).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "获取尺寸档案失败")
		return
	}
	result := make([]profileResponse, 0, len(profiles))
	for _, profile := range profiles {
		result = append(result, toProfileResponse(profile))
	}
	response.Success(c, gin.H{"list": result})
}

func GetProfile(c *gin.Context) {
	profile, err := findOwnedProfile(c.GetUint("userID"), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "尺寸档案不存在")
		return
	}
	response.Success(c, toProfileResponse(profile))
}

func CreateProfile(c *gin.Context) {
	var input profileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	fingers, err := validateProfileInput(&input)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	profile := models.NailProfile{
		UserID: c.GetUint("userID"), Name: strings.TrimSpace(input.Name),
		MeasurementMethod: input.MeasurementMethod, StandardSize: strings.ToUpper(input.StandardSize),
		ReviewStatus: initialReviewStatus(input.MeasurementMethod), IsDefault: input.IsDefault,
		Fingers: fingers,
	}
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if profile.IsDefault {
			if err := tx.Model(&models.NailProfile{}).Where("user_id = ?", profile.UserID).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(&profile).Error
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "创建尺寸档案失败")
		return
	}
	created, _ := findOwnedProfile(profile.UserID, strconv.FormatUint(uint64(profile.ID), 10))
	response.SuccessWithMsg(c, "尺寸档案已创建", toProfileResponse(created))
}

func UpdateProfile(c *gin.Context) {
	profile, err := findOwnedProfile(c.GetUint("userID"), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "尺寸档案不存在")
		return
	}
	var input profileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请求参数错误")
		return
	}
	fingers, err := validateProfileInput(&input)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if input.IsDefault {
			if err := tx.Model(&models.NailProfile{}).
				Where("user_id = ? AND id <> ?", profile.UserID, profile.ID).
				Update("is_default", false).Error; err != nil {
				return err
			}
		}
		updates := map[string]interface{}{
			"name": strings.TrimSpace(input.Name), "measurement_method": input.MeasurementMethod,
			"standard_size": strings.ToUpper(input.StandardSize), "is_default": input.IsDefault,
			"review_status": initialReviewStatus(input.MeasurementMethod), "review_note": "",
		}
		if err := tx.Model(&profile).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.Where("nail_profile_id = ?", profile.ID).Delete(&models.NailProfileFinger{}).Error; err != nil {
			return err
		}
		for i := range fingers {
			fingers[i].NailProfileID = profile.ID
		}
		if len(fingers) > 0 {
			return tx.Create(&fingers).Error
		}
		return nil
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "更新尺寸档案失败")
		return
	}
	updated, _ := findOwnedProfile(profile.UserID, c.Param("id"))
	response.SuccessWithMsg(c, "尺寸档案已更新", toProfileResponse(updated))
}

func DeleteProfile(c *gin.Context) {
	profile, err := findOwnedProfile(c.GetUint("userID"), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "尺寸档案不存在")
		return
	}
	var cartCount int64
	if err := database.DB.Model(&models.Cart{}).Where("nail_profile_id = ?", profile.ID).Count(&cartCount).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "删除尺寸档案失败")
		return
	}
	if cartCount > 0 {
		response.Error(c, http.StatusConflict, 409, "该档案正在购物车中使用，请先移除相关商品")
		return
	}
	if err := database.DB.Select("Fingers", "Images").Delete(&profile).Error; err != nil {
		response.Error(c, http.StatusInternalServerError, 500, "删除尺寸档案失败")
		return
	}
	for _, image := range profile.Images {
		removeImage(image.ImageURL)
	}
	response.SuccessWithMsg(c, "尺寸档案已删除", nil)
}

func UploadProfileImage(c *gin.Context) {
	profile, err := findOwnedProfile(c.GetUint("userID"), c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, 404, "尺寸档案不存在")
		return
	}
	if len(profile.Images) >= 5 {
		response.Error(c, http.StatusBadRequest, 400, "每份尺寸档案最多上传5张测量图片")
		return
	}
	file, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请选择测量图片")
		return
	}
	imageURL, err := saveImage(file, "nail-profiles")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	image := models.NailProfileImage{
		NailProfileID: profile.ID, Hand: normalizeHand(c.PostForm("hand")),
		Finger: normalizeFinger(c.PostForm("finger")), ImageURL: imageURL,
	}
	if err := database.DB.Create(&image).Error; err != nil {
		removeImage(imageURL)
		response.Error(c, http.StatusInternalServerError, 500, "保存测量图片失败")
		return
	}
	response.SuccessWithMsg(c, "测量图片已上传", image)
}

func UploadReferenceImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, "请选择参考图片")
		return
	}
	imageURL, err := saveImage(file, "references")
	if err != nil {
		response.Error(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(c, gin.H{"image_url": imageURL})
}

func ResolveOption(options []Option, code string) (Option, bool) {
	for _, option := range options {
		if option.Code == code {
			return option, true
		}
	}
	return Option{}, false
}

func ResolveConfiguration(shapeCode, lengthCode, finishCode string) (Option, Option, Option, float64, error) {
	shape, ok := ResolveOption(ShapeOptions, shapeCode)
	if !ok {
		return Option{}, Option{}, Option{}, 0, errors.New("请选择有效甲型")
	}
	length, ok := ResolveOption(LengthOptions, lengthCode)
	if !ok {
		return Option{}, Option{}, Option{}, 0, errors.New("请选择有效长度")
	}
	if finishCode == "" {
		finishCode = "glossy"
	}
	finish, ok := ResolveOption(FinishOptions, finishCode)
	if !ok {
		return Option{}, Option{}, Option{}, 0, errors.New("请选择有效表面效果")
	}
	return shape, length, finish, shape.AdditionalPrice + length.AdditionalPrice + finish.AdditionalPrice, nil
}

func ProfileSnapshot(profile models.NailProfile) string {
	data := struct {
		ProfileID         uint                       `json:"profile_id"`
		Name              string                     `json:"name"`
		MeasurementMethod string                     `json:"measurement_method"`
		StandardSize      string                     `json:"standard_size"`
		ReviewStatus      string                     `json:"review_status"`
		Fingers           []models.NailProfileFinger `json:"fingers"`
	}{profile.ID, profile.Name, profile.MeasurementMethod, profile.StandardSize, profile.ReviewStatus, profile.Fingers}
	encoded, _ := json.Marshal(data)
	return string(encoded)
}

func findOwnedProfile(userID uint, id string) (models.NailProfile, error) {
	var profile models.NailProfile
	err := database.DB.Preload("Fingers").Preload("Images").
		Where("id = ? AND user_id = ?", id, userID).First(&profile).Error
	return profile, err
}

func validateProfileInput(input *profileInput) ([]models.NailProfileFinger, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.MeasurementMethod = strings.TrimSpace(input.MeasurementMethod)
	input.StandardSize = strings.ToUpper(strings.TrimSpace(input.StandardSize))
	if input.Name == "" || len([]rune(input.Name)) > 80 {
		return nil, errors.New("请输入有效的档案名称")
	}
	allowedMethods := map[string]bool{"standard_size": true, "soft_tape": true, "sizing_kit": true, "photo_assist": true}
	if !allowedMethods[input.MeasurementMethod] {
		return nil, errors.New("请选择有效的测量方式")
	}
	if input.MeasurementMethod == "standard_size" {
		if !map[string]bool{"XS": true, "S": true, "M": true, "L": true}[input.StandardSize] {
			return nil, errors.New("请选择有效的标准尺码")
		}
		return []models.NailProfileFinger{}, nil
	}
	if len(input.Fingers) != 10 {
		return nil, errors.New("请完整填写左右手十指尺寸")
	}
	validHands := map[string]bool{"left": true, "right": true}
	validFingers := map[string]bool{"thumb": true, "index": true, "middle": true, "ring": true, "pinky": true}
	seen := make(map[string]bool, 10)
	result := make([]models.NailProfileFinger, 0, 10)
	for _, finger := range input.Fingers {
		if !validHands[finger.Hand] || !validFingers[finger.Finger] {
			return nil, errors.New("十指尺寸数据无效")
		}
		key := finger.Hand + ":" + finger.Finger
		if seen[key] {
			return nil, errors.New("十指尺寸存在重复项")
		}
		seen[key] = true
		if finger.WidthTenthsMM < 40 || finger.WidthTenthsMM > 300 {
			return nil, fmt.Errorf("%s尺寸超出合理录入范围", fingerLabel(finger.Hand, finger.Finger))
		}
		result = append(result, models.NailProfileFinger{Hand: finger.Hand, Finger: finger.Finger, WidthTenthsMM: finger.WidthTenthsMM})
	}
	return result, nil
}

func initialReviewStatus(method string) string {
	return "self_reported"
}

func toProfileResponse(profile models.NailProfile) profileResponse {
	return profileResponse{
		ID: profile.ID, Name: profile.Name, MeasurementMethod: profile.MeasurementMethod,
		StandardSize: profile.StandardSize, ReviewStatus: profile.ReviewStatus,
		ReviewNote: profile.ReviewNote, IsDefault: profile.IsDefault,
		Fingers: profile.Fingers, Images: profile.Images, CreatedAt: profile.CreatedAt,
	}
}

func saveImage(file *multipart.FileHeader, category string) (string, error) {
	if file.Size <= 0 || file.Size > maxImageSize {
		return "", errors.New("图片大小不能超过5MB")
	}
	source, err := file.Open()
	if err != nil {
		return "", errors.New("读取图片失败")
	}
	defer source.Close()
	header := make([]byte, 512)
	n, err := source.Read(header)
	if err != nil && err != io.EOF {
		return "", errors.New("读取图片失败")
	}
	contentType := http.DetectContentType(header[:n])
	extensions := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
	extension, ok := extensions[contentType]
	if !ok {
		return "", errors.New("仅支持 JPG、PNG 或 WebP 图片")
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return "", errors.New("读取图片失败")
	}
	directory := filepath.Join(config.AppConfig.UploadDir, category)
	if err := os.MkdirAll(directory, 0755); err != nil {
		return "", errors.New("创建图片目录失败")
	}
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), extension)
	targetPath := filepath.Join(directory, filename)
	target, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return "", errors.New("保存图片失败")
	}
	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		_ = os.Remove(targetPath)
		return "", errors.New("保存图片失败")
	}
	if err := target.Close(); err != nil {
		_ = os.Remove(targetPath)
		return "", errors.New("保存图片失败")
	}
	return "/uploads/" + category + "/" + filename, nil
}

func removeImage(imageURL string) {
	prefix := "/uploads/"
	if !strings.HasPrefix(imageURL, prefix) {
		return
	}
	relative := strings.TrimPrefix(imageURL, prefix)
	path := filepath.Clean(filepath.Join(config.AppConfig.UploadDir, filepath.FromSlash(relative)))
	root, _ := filepath.Abs(config.AppConfig.UploadDir)
	absolute, _ := filepath.Abs(path)
	if absolute == root || !strings.HasPrefix(absolute, root+string(os.PathSeparator)) {
		return
	}
	_ = os.Remove(absolute)
}

func normalizeHand(value string) string {
	if value == "left" || value == "right" {
		return value
	}
	return ""
}

func normalizeFinger(value string) string {
	valid := map[string]bool{"thumb": true, "index": true, "middle": true, "ring": true, "pinky": true}
	if valid[value] {
		return value
	}
	return ""
}

func fingerLabel(hand, finger string) string {
	hands := map[string]string{"left": "左手", "right": "右手"}
	fingers := map[string]string{"thumb": "大拇指", "index": "食指", "middle": "中指", "ring": "无名指", "pinky": "小拇指"}
	return hands[hand] + fingers[finger]
}

package database

import (
	"nail_ecommerce_backend/config"
	"nail_ecommerce_backend/database/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := config.AppConfig.DBPath
	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// 旧版购物车只允许同一商品一条记录；定制配置上线后，同一商品的不同配置需要独立存在。
	if DB.Migrator().HasIndex(&models.Cart{}, "idx_cart_user_product") {
		if err := DB.Migrator().DropIndex(&models.Cart{}, "idx_cart_user_product"); err != nil {
			panic("failed to migrate cart unique index")
		}
	}

	// 自动迁移数据库表
	if err := DB.AutoMigrate(
		&models.User{}, &models.Product{}, &models.NailProfile{}, &models.NailProfileFinger{},
		&models.NailProfileImage{}, &models.Cart{}, &models.Order{}, &models.OrderItem{},
	); err != nil {
		panic("failed to migrate database")
	}

	// 购物车是临时数据，清理旧版本遗留的软删除记录，避免继续显示或占用唯一索引。
	if err := DB.Unscoped().Where("deleted_at IS NOT NULL").Delete(&models.Cart{}).Error; err != nil {
		panic("failed to clean deleted cart items")
	}
	// 尺寸由用户自行确认，迁移旧版审核状态和受其影响的订单项。
	if err := DB.Model(&models.NailProfile{}).
		Where("review_status IN ?", []string{"pending", "rejected"}).
		Updates(map[string]interface{}{"review_status": "self_reported", "review_note": ""}).Error; err != nil {
		panic("failed to migrate nail profile review status")
	}
	if err := DB.Model(&models.OrderItem{}).
		Where("customization_status = ?", "pending_review").
		Update("customization_status", "confirmed").Error; err != nil {
		panic("failed to migrate order customization status")
	}

	// 初始化管理员账号
	initAdmin()
}

// initAdmin 初始化管理员账号
func initAdmin() {
	var admin models.User
	result := DB.Where("username = ?", config.AppConfig.AdminUsername).First(&admin)
	if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
		panic("failed to query initial administrator")
	}
	if result.Error != nil && result.Error == gorm.ErrRecordNotFound {
		// 创建管理员账号
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(config.AppConfig.AdminPassword), bcrypt.DefaultCost)
		if err != nil {
			panic("failed to hash initial administrator password")
		}
		admin := models.User{
			Username: config.AppConfig.AdminUsername,
			Password: string(hashedPassword),
			Role:     "admin",
		}
		if err := DB.Create(&admin).Error; err != nil {
			panic("failed to create initial administrator")
		}
	}
}

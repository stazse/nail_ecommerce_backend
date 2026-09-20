package product

import (
	"nail_ecommerce_backend/database"
	"nail_ecommerce_backend/database/models"
)

// CreateProduct 创建商品
func CreateProduct(product *models.Product) error {
	return database.DB.Create(product).Error
}

// GetAllProducts 获取所有商品
func GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := database.DB.Find(&products).Error
	if err != nil {
		return nil, err
	}
	return products, nil
}

func UpdateProductInDB(product *models.Product) error {
  return database.DB.Save(product).Error
}
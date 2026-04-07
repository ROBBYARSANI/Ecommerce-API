package mysql

import (
	"github.com/robby/ecommerce-api/internal/entity"
	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *entity.Product) error
	GetByID(id uint) (*entity.Product, error)
	GetAll(page, limit int, filters map[string]interface{}) ([]entity.Product, int64, error)
	GetByStoreID(storeID uint) ([]entity.Product, error)
	Update(id uint, product *entity.Product) error
	Delete(id uint) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) GetByID(id uint) (*entity.Product, error) {
	var product entity.Product
	if err := r.db.Preload("Store").Preload("Category").First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) GetAll(page, limit int, filters map[string]interface{}) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := r.db.Model(&entity.Product{}).Preload("Store").Preload("Category")

	// Apply filters if any
	if storeID, ok := filters["store_id"]; ok {
		query = query.Where("store_id = ?", storeID)
	}
	if categoryID, ok := filters["category_id"]; ok {
		query = query.Where("category_id = ?", categoryID)
	}
	if search, ok := filters["search"]; ok {
		query = query.Where("name LIKE ?", "%"+search.(string)+"%")
	}

	// Get total count
	query.Count(&total)

	// Apply pagination
	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&products).Error

	return products, total, err
}

func (r *productRepository) GetByStoreID(storeID uint) ([]entity.Product, error) {
	var products []entity.Product
	err := r.db.Preload("Category").Where("store_id = ?", storeID).Find(&products).Error
	return products, err
}

func (r *productRepository) Update(id uint, product *entity.Product) error {
	return r.db.Model(&entity.Product{}).Where("id = ?", id).Updates(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Product{}, id).Error
}

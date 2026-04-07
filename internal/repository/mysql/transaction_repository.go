package mysql

import (
	"github.com/robby/ecommerce-api/internal/entity"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(transaction *entity.Transaction) error
	GetByID(id uint) (*entity.Transaction, error)
	GetAll(page, limit int, filters map[string]interface{}) ([]entity.Transaction, int64, error)
	Update(id uint, transaction *entity.Transaction) error
	AddProductLog(productLog *entity.ProductLog) error
	GetProductLogsByTransactionID(transactionID uint) ([]entity.ProductLog, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(transaction *entity.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepository) GetByID(id uint) (*entity.Transaction, error) {
	var transaction entity.Transaction
	if err := r.db.Preload("User").Preload("Address").Preload("ProductLogs").First(&transaction, id).Error; err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *transactionRepository) GetAll(page, limit int, filters map[string]interface{}) ([]entity.Transaction, int64, error) {
	var transactions []entity.Transaction
	var total int64

	query := r.db.Preload("User").Preload("Address").Preload("ProductLogs")

	// Apply filters
	if userID, ok := filters["user_id"]; ok {
		query = query.Where("user_id = ?", userID)
	}
	if status, ok := filters["status"]; ok {
		query = query.Where("status = ?", status)
	}

	// Get total count
	query.Model(&entity.Transaction{}).Count(&total)

	// Apply pagination
	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&transactions).Error

	return transactions, total, err
}

func (r *transactionRepository) Update(id uint, transaction *entity.Transaction) error {
	return r.db.Model(&entity.Transaction{}).Where("id = ?", id).Updates(transaction).Error
}

func (r *transactionRepository) AddProductLog(productLog *entity.ProductLog) error {
	return r.db.Create(productLog).Error
}

func (r *transactionRepository) GetProductLogsByTransactionID(transactionID uint) ([]entity.ProductLog, error) {
	var productLogs []entity.ProductLog
	err := r.db.Where("transaction_id = ?", transactionID).Find(&productLogs).Error
	return productLogs, err
}

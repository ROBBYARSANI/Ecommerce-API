package usecase

import (
	"errors"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"
)

type TransactionUsecase interface {
	CreateTransaction(userID uint, transaction *entity.Transaction) (*entity.Transaction, error)
	CreateTransactionWithProducts(userID, addressID uint, products []map[string]interface{}, status string) (*entity.Transaction, error)
	GetTransaction(id, userID uint) (*entity.Transaction, error)
	ListTransactions(userID uint, page, limit int) ([]entity.Transaction, int64, error)
	UpdateTransactionStatus(id, userID uint, status string) error
}

type transactionUsecase struct {
	transactionRepo mysql.TransactionRepository
	productRepo     mysql.ProductRepository
}

func NewTransactionUsecase(transactionRepo mysql.TransactionRepository, productRepo mysql.ProductRepository) TransactionUsecase {
	return &transactionUsecase{
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
	}
}

func (u *transactionUsecase) CreateTransaction(userID uint, transaction *entity.Transaction) (*entity.Transaction, error) {
	if transaction.AlamatID == 0 {
		return nil, errors.New("address_id is required")
	}
	if transaction.HargaTotal <= 0 {
		return nil, errors.New("total_price must be greater than 0")
	}

	transaction.UserID = userID
	if transaction.Status == "" {
		transaction.Status = "pending"
	}

	if err := u.transactionRepo.Create(transaction); err != nil {
		return nil, err
	}

	return transaction, nil
}

func (u *transactionUsecase) GetTransaction(id, userID uint) (*entity.Transaction, error) {
	transaction, err := u.transactionRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("transaction not found")
	}

	if transaction.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return transaction, nil
}

func (u *transactionUsecase) ListTransactions(userID uint, page, limit int) ([]entity.Transaction, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	filters := make(map[string]interface{})
	filters["user_id"] = userID

	transactions, total, err := u.transactionRepo.GetAll(page, limit, filters)
	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (u *transactionUsecase) UpdateTransactionStatus(id, userID uint, status string) error {
	if status == "" {
		return errors.New("status is required")
	}

	if status != "pending" && status != "completed" && status != "cancelled" {
		return errors.New("invalid status")
	}

	transaction, err := u.transactionRepo.GetByID(id)
	if err != nil {
		return errors.New("transaction not found")
	}

	if transaction.UserID != userID {
		return errors.New("unauthorized")
	}

	transaction.Status = status
	return u.transactionRepo.Update(id, transaction)
}

func (u *transactionUsecase) CreateTransactionWithProducts(userID, addressID uint, products []map[string]interface{}, status string) (*entity.Transaction, error) {
	if addressID == 0 {
		return nil, errors.New("address_id is required")
	}
	if len(products) == 0 {
		return nil, errors.New("at least one product is required")
	}

	// Validate and fetch product data, calculate total price
	var totalPrice int64 = 0
	detailTrx := make([]entity.DetailTransaksi, 0)

	for _, p := range products {
		productID, ok := p["product_id"].(float64)
		if !ok {
			return nil, errors.New("product_id must be a number")
		}
		quantity, ok := p["quantity"].(float64)
		if !ok {
			return nil, errors.New("quantity must be a number")
		}

		if int(quantity) <= 0 {
			return nil, errors.New("quantity must be greater than 0")
		}

		// Fetch product details
		product, err := u.productRepo.GetByID(uint(productID))
		if err != nil {
			return nil, errors.New("product not found")
		}

		if product.Stok < int(quantity) {
			return nil, errors.New("insufficient product stock")
		}

		itemTotal := product.HargaReseller * int64(quantity)
		totalPrice += itemTotal
		detailTrx = append(detailTrx, entity.DetailTransaksi{
			ProductID:  uint(productID),
			Kuantitas:  int(quantity),
			HargaTotal: itemTotal,
		})
	}

	if totalPrice <= 0 {
		return nil, errors.New("total_price must be greater than 0")
	}

	// Create transaction
	transaction := &entity.Transaction{
		UserID:     userID,
		AlamatID:   addressID,
		HargaTotal: totalPrice,
		Status:     status,
		DetailTrx:  detailTrx,
	}

	if transaction.Status == "" {
		transaction.Status = "pending"
	}

	if err := u.transactionRepo.Create(transaction); err != nil {
		return nil, err
	}

	return transaction, nil
}

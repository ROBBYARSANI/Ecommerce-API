package usecase

import (
	"errors"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"
)

type ProductUsecase interface {
	CreateProduct(storeID uint, product *entity.Product) (*entity.Product, error)
	GetProduct(id uint) (*entity.Product, error)
	ListProducts(page, limit int, filters map[string]interface{}) ([]entity.Product, int64, error)
	UpdateProduct(id uint, storeID uint, product *entity.Product) (*entity.Product, error)
	DeleteProduct(id uint, storeID uint) error
}

type productUsecase struct {
	productRepo mysql.ProductRepository
}

func NewProductUsecase(productRepo mysql.ProductRepository) ProductUsecase {
	return &productUsecase{productRepo: productRepo}
}

func (u *productUsecase) CreateProduct(storeID uint, product *entity.Product) (*entity.Product, error) {
	if product.NamaProduk == "" {
		return nil, errors.New("product name is required")
	}
	if product.HargaReseller <= 0 {
		return nil, errors.New("product price must be greater than 0")
	}
	if product.CategoryID == 0 {
		return nil, errors.New("category_id is required")
	}

	product.TokoID = storeID
	if err := u.productRepo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (u *productUsecase) GetProduct(id uint) (*entity.Product, error) {
	return u.productRepo.GetByID(id)
}

func (u *productUsecase) ListProducts(page, limit int, filters map[string]interface{}) ([]entity.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	return u.productRepo.GetAll(page, limit, filters)
}

func (u *productUsecase) UpdateProduct(id uint, storeID uint, product *entity.Product) (*entity.Product, error) {
	existingProduct, err := u.productRepo.GetByID(id)
	if err != nil || existingProduct == nil {
		return nil, errors.New("product not found")
	}

	// Check ownership - product must belong to the same store
	if existingProduct.TokoID != storeID {
		return nil, errors.New("unauthorized: product does not belong to your store")
	}

	if err := u.productRepo.Update(id, product); err != nil {
		return nil, err
	}

	return product, nil
}

func (u *productUsecase) DeleteProduct(id uint, storeID uint) error {
	product, err := u.productRepo.GetByID(id)
	if err != nil || product == nil {
		return errors.New("product not found")
	}

	// Check ownership
	if product.TokoID != storeID {
		return errors.New("unauthorized: product does not belong to your store")
	}

	return u.productRepo.Delete(id)
}

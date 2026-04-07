package usecase

import (
	"errors"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"
)

type StoreUsecase interface {
	CreateStore(userID uint, req *CreateStoreRequest) (*entity.Store, error)
	GetMyStore(userID uint) (*entity.Store, error)
	GetStore(storeID uint) (*entity.Store, error)
	ListStores(page, limit int, search string) ([]entity.Store, int64, error)
	UpdateStore(storeID uint, userID uint, req *UpdateStoreRequest) (*entity.Store, error)
}

type CreateStoreRequest struct {
	NamaToko string `json:"nama_toko" binding:"required"`
}

type UpdateStoreRequest struct {
	NamaToko string `json:"nama_toko"`
}

type storeUsecase struct {
	storeRepository mysql.StoreRepository
}

func NewStoreUsecase(storeRepository mysql.StoreRepository) StoreUsecase {
	return &storeUsecase{
		storeRepository: storeRepository,
	}
}

// CreateStore creates a new store for a user
func (u *storeUsecase) CreateStore(userID uint, req *CreateStoreRequest) (*entity.Store, error) {
	if req.NamaToko == "" {
		return nil, errors.New("name is required")
	}

	store := &entity.Store{
		UserID:   userID,
		NamaToko: req.NamaToko,
	}

	err := u.storeRepository.Create(store)
	if err != nil {
		return nil, err
	}

	return store, nil
}

// GetMyStore retrieves the current user's store
func (u *storeUsecase) GetMyStore(userID uint) (*entity.Store, error) {
	store, err := u.storeRepository.GetByUserID(userID)
	if err != nil {
		return nil, errors.New("store not found")
	}

	return store, nil
}

// GetStore retrieves a store by ID
func (u *storeUsecase) GetStore(storeID uint) (*entity.Store, error) {
	store, err := u.storeRepository.GetByID(storeID)
	if err != nil {
		return nil, errors.New("store not found")
	}

	return store, nil
}

// ListStores retrieves a paginated list of all stores with optional search
func (u *storeUsecase) ListStores(page, limit int, search string) ([]entity.Store, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	stores, total, err := u.storeRepository.GetAll(page, limit, search)
	if err != nil {
		return nil, 0, err
	}

	return stores, total, nil
}

// UpdateStore updates a store (only by owner)
func (u *storeUsecase) UpdateStore(storeID uint, userID uint, req *UpdateStoreRequest) (*entity.Store, error) {
	store, err := u.storeRepository.GetByID(storeID)
	if err != nil {
		return nil, errors.New("store not found")
	}

	// Check if the user is the owner
	if store.UserID != userID {
		return nil, errors.New("unauthorized: you are not the owner of this store")
	}

	// Update fields if provided
	if req.NamaToko != "" {
		store.NamaToko = req.NamaToko
	}

	err = u.storeRepository.Update(storeID, store)
	if err != nil {
		return nil, err
	}

	return store, nil
}

package mysql

import (
	"github.com/robby/ecommerce-api/internal/entity"
	"gorm.io/gorm"
)

type StoreRepository interface {
	Create(toko *entity.Store) error
	GetByID(id uint) (*entity.Store, error)
	GetByUserID(userID uint) (*entity.Store, error)
	GetAll(page, limit int, search string) ([]entity.Store, int64, error)
	Update(id uint, toko *entity.Store) error
}

type storeRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) StoreRepository {
	return &storeRepository{db: db}
}

func (r *storeRepository) Create(toko *entity.Store) error {
	return r.db.Create(toko).Error
}

func (r *storeRepository) GetByID(id uint) (*entity.Store, error) {
	var toko entity.Store
	if err := r.db.First(&toko, id).Error; err != nil {
		return nil, err
	}
	return &toko, nil
}

func (r *storeRepository) GetByUserID(userID uint) (*entity.Store, error) {
	var toko entity.Store
	if err := r.db.Where("user_id = ?", userID).First(&toko).Error; err != nil {
		return nil, err
	}
	return &toko, nil
}

func (r *storeRepository) GetAll(page, limit int, search string) ([]entity.Store, int64, error) {
	var tokos []entity.Store
	var total int64

	query := r.db
	if search != "" {
		query = query.Where("nama_toko LIKE ?", "%"+search+"%")
	}

	if err := query.Model(&entity.Store{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&tokos).Error; err != nil {
		return nil, 0, err
	}

	return tokos, total, nil
}

func (r *storeRepository) Update(id uint, toko *entity.Store) error {
	return r.db.Model(&entity.Store{}).Where("id = ?", id).Updates(toko).Error
}

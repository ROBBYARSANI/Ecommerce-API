package mysql

import (
	"github.com/robby/ecommerce-api/internal/entity"
	"gorm.io/gorm"
)

type AddressRepository interface {
	Create(address *entity.Address) error
	GetByID(id uint) (*entity.Address, error)
	GetByUserID(userID uint, page, limit int) ([]entity.Address, int64, error)
	Update(id uint, address *entity.Address) error
	Delete(id uint) error
}

type addressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{db: db}
}

func (r *addressRepository) Create(alamat *entity.Address) error {
	return r.db.Create(alamat).Error
}

func (r *addressRepository) GetByID(id uint) (*entity.Address, error) {
	var alamat entity.Address
	if err := r.db.First(&alamat, id).Error; err != nil {
		return nil, err
	}
	return &alamat, nil
}

func (r *addressRepository) GetByUserID(userID uint, page, limit int) ([]entity.Address, int64, error) {
	var alamats []entity.Address
	var total int64

	if err := r.db.Where("user_id = ?", userID).Model(&entity.Address{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := r.db.Where("user_id = ?", userID).Offset(offset).Limit(limit).Find(&alamats).Error; err != nil {
		return nil, 0, err
	}

	return alamats, total, nil
}

func (r *addressRepository) Update(id uint, alamat *entity.Address) error {
	return r.db.Model(&entity.Address{}).Where("id = ?", id).Updates(alamat).Error
}

func (r *addressRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Address{}, id).Error
}

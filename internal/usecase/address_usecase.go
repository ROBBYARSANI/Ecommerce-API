package usecase

import (
	"errors"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"
)

type AddressUsecase interface {
	CreateAddress(userID uint, alamat *entity.Address) error
	GetAddress(id uint) (*entity.Address, error)
	ListAddresses(userID uint, page, limit int) ([]entity.Address, int64, error)
	UpdateAddress(id uint, userID uint, alamat *entity.Address) error
	DeleteAddress(id uint, userID uint) error
}

type addressUsecase struct {
	alamatRepo mysql.AddressRepository
}

func NewAddressUsecase(alamatRepo mysql.AddressRepository) AddressUsecase {
	return &addressUsecase{alamatRepo: alamatRepo}
}

func (u *addressUsecase) CreateAddress(userID uint, alamat *entity.Address) error {
	alamat.UserID = userID
	return u.alamatRepo.Create(alamat)
}

func (u *addressUsecase) GetAddress(id uint) (*entity.Address, error) {
	return u.alamatRepo.GetByID(id)
}

func (u *addressUsecase) ListAddresses(userID uint, page, limit int) ([]entity.Address, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 10
	}
	return u.alamatRepo.GetByUserID(userID, page, limit)
}

func (u *addressUsecase) UpdateAddress(id uint, userID uint, alamat *entity.Address) error {
	existing, err := u.alamatRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return errors.New("unauthorized")
	}
	return u.alamatRepo.Update(id, alamat)
}

func (u *addressUsecase) DeleteAddress(id uint, userID uint) error {
	existing, err := u.alamatRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existing.UserID != userID {
		return errors.New("unauthorized")
	}
	return u.alamatRepo.Delete(id)
}

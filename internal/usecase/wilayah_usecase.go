package usecase

import (
	"github.com/robby/ecommerce-api/internal/repository/external"
)

type WilayahUsecase interface {
	GetProvinces() ([]external.Province, error)
	GetCities(provinceID string) ([]external.City, error)
	GetDistricts(cityID string) ([]external.District, error)
}

type wilayahUsecase struct {
	wilayahRepo external.WilayahRepository
}

func NewWilayahUsecase(wilayahRepo external.WilayahRepository) WilayahUsecase {
	return &wilayahUsecase{
		wilayahRepo: wilayahRepo,
	}
}

func (u *wilayahUsecase) GetProvinces() ([]external.Province, error) {
	return u.wilayahRepo.GetProvinces()
}

func (u *wilayahUsecase) GetCities(provinceID string) ([]external.City, error) {
	if provinceID == "" {
		return nil, ErrInvalidProvinceID
	}
	return u.wilayahRepo.GetCities(provinceID)
}

func (u *wilayahUsecase) GetDistricts(cityID string) ([]external.District, error) {
	if cityID == "" {
		return nil, ErrInvalidCityID
	}
	return u.wilayahRepo.GetDistricts(cityID)
}

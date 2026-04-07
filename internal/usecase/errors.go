package usecase

import "errors"

var (
	ErrInvalidProvinceID = errors.New("invalid province id")
	ErrInvalidCityID     = errors.New("invalid city id")
	ErrInvalidInput      = errors.New("invalid input")
)

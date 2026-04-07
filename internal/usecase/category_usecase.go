package usecase

import (
	"errors"

	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/repository/mysql"
)

type CategoryUsecase interface {
	CreateCategory(req CreateCategoryRequest) (*entity.Category, error)
	GetCategory(id uint) (*entity.Category, error)
	ListCategories(page, limit int) ([]entity.Category, int64, error)
	UpdateCategory(id uint, req UpdateCategoryRequest) error
	DeleteCategory(id uint) error
}

type categoryUsecase struct {
	categoryRepo mysql.CategoryRepository
}

type CreateCategoryRequest struct {
	NamaCategory string `json:"nama_category" validate:"required"`
}

type UpdateCategoryRequest struct {
	NamaCategory string `json:"nama_category"`
}

func NewCategoryUsecase(categoryRepo mysql.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{
		categoryRepo: categoryRepo,
	}
}

func (u *categoryUsecase) CreateCategory(req CreateCategoryRequest) (*entity.Category, error) {
	category := &entity.Category{
		NamaCategory: req.NamaCategory,
	}

	if err := u.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (u *categoryUsecase) GetCategory(id uint) (*entity.Category, error) {
	return u.categoryRepo.GetByID(id)
}

func (u *categoryUsecase) ListCategories(page, limit int) ([]entity.Category, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return u.categoryRepo.GetAll(page, limit)
}

func (u *categoryUsecase) UpdateCategory(id uint, req UpdateCategoryRequest) error {
	category, err := u.categoryRepo.GetByID(id)
	if err != nil {
		return err
	}
	if category == nil {
		return errors.New("category not found")
	}

	if req.NamaCategory != "" {
		category.NamaCategory = req.NamaCategory
	}

	return u.categoryRepo.Update(category)
}

func (u *categoryUsecase) DeleteCategory(id uint) error {
	category, err := u.categoryRepo.GetByID(id)
	if err != nil {
		return err
	}
	if category == nil {
		return errors.New("category not found")
	}

	return u.categoryRepo.Delete(id)
}

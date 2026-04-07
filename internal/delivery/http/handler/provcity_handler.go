package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robby/ecommerce-api/internal/entity"
	"gorm.io/gorm"
)

type ProvcityHandler struct {
	db *gorm.DB
}

func NewProvcityHandler(db *gorm.DB) *ProvcityHandler {
	return &ProvcityHandler{db: db}
}

func (h *ProvcityHandler) ListProvinces(c *fiber.Ctx) error {
	var provinces []entity.Province
	if err := h.db.Find(&provinces).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get provinces",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    provinces,
	})
}

func (h *ProvcityHandler) ListCities(c *fiber.Ctx) error {
	provID := c.Params("prov_id")

	var cities []entity.City
	if err := h.db.Where("province_id = ?", provID).Find(&cities).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get cities",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	if len(cities) == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"Province not found"},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    cities,
	})
}

func (h *ProvcityHandler) DetailProvince(c *fiber.Ctx) error {
	provID := c.Params("prov_id")

	var province entity.Province
	if err := h.db.Where("id = ?", provID).First(&province).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to GET data",
				"errors":  []string{"Province not found"},
				"data":    nil,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get province",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    province,
	})
}

func (h *ProvcityHandler) DetailCity(c *fiber.Ctx) error {
	cityID := c.Params("city_id")

	var city entity.City
	if err := h.db.Where("id = ?", cityID).First(&city).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"status":  false,
				"message": "Failed to GET data",
				"errors":  []string{"City not found"},
				"data":    nil,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get city",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    city,
	})
}

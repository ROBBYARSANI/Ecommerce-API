package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/robby/ecommerce-api/internal/usecase"
)

type WilayahHandler struct {
	wilayahUsecase usecase.WilayahUsecase
}

func NewWilayahHandler(wilayahUsecase usecase.WilayahUsecase) *WilayahHandler {
	return &WilayahHandler{
		wilayahUsecase: wilayahUsecase,
	}
}

func (h *WilayahHandler) GetProvinces(c *fiber.Ctx) error {
	provinces, err := h.wilayahUsecase.GetProvinces()
	if err != nil {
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

func (h *WilayahHandler) GetCities(c *fiber.Ctx) error {
	provinceID := c.Params("province_id")
	if provinceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Invalid request",
			"errors":  []string{"province_id is required"},
			"data":    nil,
		})
	}

	cities, err := h.wilayahUsecase.GetCities(provinceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get cities",
			"errors":  []string{err.Error()},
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

func (h *WilayahHandler) GetDistricts(c *fiber.Ctx) error {
	cityID := c.Params("city_id")
	if cityID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Invalid request",
			"errors":  []string{"city_id is required"},
			"data":    nil,
		})
	}

	districts, err := h.wilayahUsecase.GetDistricts(cityID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get districts",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    districts,
	})
}

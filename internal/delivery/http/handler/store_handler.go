package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/robby/ecommerce-api/internal/usecase"
)

type StoreHandler struct {
	storeUsecase usecase.StoreUsecase
}

func NewStoreHandler(storeUsecase usecase.StoreUsecase) *StoreHandler {
	return &StoreHandler{storeUsecase: storeUsecase}
}

func (h *StoreHandler) GetMyStore(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	store, err := h.storeUsecase.GetMyStore(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get store",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    store,
	})
}
func (h *StoreHandler) GetStore(c *fiber.Ctx) error {
	id, _ := strconv.ParseUint(c.Params("id_store"), 10, 32)
	store, err := h.storeUsecase.GetStore(uint(id))
	if err != nil || store == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "Store not found",
			"errors":  []string{"store not found"},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    store,
	})
}

func (h *StoreHandler) ListStores(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	search := c.Query("name")

	stores, total, err := h.storeUsecase.ListStores(page, limit, search)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to get stores",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data": fiber.Map{
			"page":  page,
			"limit": limit,
			"data":  stores,
			"total": total,
		},
	})
}

func (h *StoreHandler) UpdateStore(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	id, _ := strconv.ParseUint(c.Params("id_store"), 10, 32)

	var req usecase.UpdateStoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Invalid request",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	store, err := h.storeUsecase.GetStore(uint(id))
	if err != nil || store == nil || store.UserID != userID {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  false,
			"message": "Unauthorized",
			"errors":  []string{"unauthorized"},
			"data":    nil,
		})
	}

	_, err = h.storeUsecase.UpdateStore(uint(id), userID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to update store",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Store updated successfully",
		"errors":  nil,
		"data":    nil,
	})
}

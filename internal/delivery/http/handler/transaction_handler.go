package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/robby/ecommerce-api/internal/usecase"
)

type TrxHandler struct {
	transactionUsecase usecase.TransactionUsecase
}

func NewTransactionHandler(transactionUsecase usecase.TransactionUsecase) *TrxHandler {
	return &TrxHandler{transactionUsecase: transactionUsecase}
}

func (h *TrxHandler) ListTransactions(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	transactions, _, err := h.transactionUsecase.ListTransactions(userID, page, limit)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data": fiber.Map{
			"data":  transactions,
			"page":  page,
			"limit": limit,
		},
	})
}

func (h *TrxHandler) GetTransaction(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	id, _ := strconv.ParseUint(c.Params("id"), 10, 32)
	transaction, err := h.transactionUsecase.GetTransaction(uint(id), userID)
	if err != nil || transaction == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "Transaction not found",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to get data",
		"errors":  nil,
		"data":    transaction,
	})
}

func (h *TrxHandler) CreateTransaction(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var req struct {
		AddressID uint `json:"address_id"`
		Products  []struct {
			ProductID uint `json:"product_id"`
			Quantity  int  `json:"quantity"`
		} `json:"products"`
		Status string `json:"status"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	// Convert products to map format for usecase
	products := make([]map[string]interface{}, len(req.Products))
	for i, p := range req.Products {
		products[i] = map[string]interface{}{
			"product_id": float64(p.ProductID),
			"quantity":   float64(p.Quantity),
		}
	}

	result, err := h.transactionUsecase.CreateTransactionWithProducts(userID, req.AddressID, products, req.Status)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to POST data",
		"errors":  nil,
		"data":    result.ID,
	})
}

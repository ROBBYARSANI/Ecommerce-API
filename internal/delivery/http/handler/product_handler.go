package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/robby/ecommerce-api/internal/entity"
	"github.com/robby/ecommerce-api/internal/usecase"
)

type ProductHandler struct {
	productUsecase usecase.ProductUsecase
}

func NewProductHandler(productUsecase usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUsecase: productUsecase}
}

func (h *ProductHandler) ListProducts(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	filters := make(map[string]interface{})
	if nama := c.Query("nama_produk"); nama != "" {
		filters["nama_produk"] = nama
	}
	if categoryID := c.Query("category_id"); categoryID != "" {
		cid, _ := strconv.ParseUint(categoryID, 10, 32)
		filters["category_id"] = uint(cid)
	}
	if tokoID := c.Query("toko_id"); tokoID != "" {
		tid, _ := strconv.ParseUint(tokoID, 10, 32)
		filters["toko_id"] = uint(tid)
	}
	if minPrice := c.Query("min_harga"); minPrice != "" {
		mp, _ := strconv.ParseInt(minPrice, 10, 64)
		filters["min_harga"] = mp
	}
	if maxPrice := c.Query("max_harga"); maxPrice != "" {
		mp, _ := strconv.ParseInt(maxPrice, 10, 64)
		filters["max_harga"] = mp
	}

	products, _, err := h.productUsecase.ListProducts(page, limit, filters)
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
			"data":  products,
			"page":  page,
			"limit": limit,
		},
	})
}

func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id, _ := strconv.ParseUint(c.Params("id"), 10, 32)
	product, err := h.productUsecase.GetProduct(uint(id))
	if err != nil || product == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to GET data",
			"errors":  []string{"No Data Product"},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to GET data",
		"errors":  nil,
		"data":    product,
	})
}

func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	storeID := userID

	var req struct {
		CategoryID    uint   `json:"category_id"`
		NamaProduk    string `json:"nama_produk"`
		Deskripsi     string `json:"deskripsi"`
		HargaReseller int64  `json:"harga_reseller"`
		HargaKonsumen int64  `json:"harga_konsumen"`
		Stok          int    `json:"stok"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to POST data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	// Convert to entity.Product
	entityProduct := &entity.Product{
		CategoryID:    req.CategoryID,
		NamaProduk:    req.NamaProduk,
		Deskripsi:     req.Deskripsi,
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
	}

	result, err := h.productUsecase.CreateProduct(storeID, entityProduct)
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

func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	id, _ := strconv.ParseUint(c.Params("id"), 10, 32)

	var req struct {
		CategoryID    uint   `json:"category_id"`
		NamaProduk    string `json:"nama_produk"`
		Deskripsi     string `json:"deskripsi"`
		HargaReseller int64  `json:"harga_reseller"`
		HargaKonsumen int64  `json:"harga_konsumen"`
		Stok          int    `json:"stok"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to PUT data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	product := &entity.Product{
		CategoryID:    req.CategoryID,
		NamaProduk:    req.NamaProduk,
		Deskripsi:     req.Deskripsi,
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
	}

	_, err := h.productUsecase.UpdateProduct(uint(id), userID, product)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to PUT data",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Succeed to PUT data",
		"errors":  nil,
		"data":    nil,
	})
}

func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	id, _ := strconv.ParseUint(c.Params("id"), 10, 32)

	if err := h.productUsecase.DeleteProduct(uint(id), userID); err != nil {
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
		"data":    "",
	})
}

func (h *ProductHandler) UploadProductImage(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	storeID := userID

	productIDStr := c.FormValue("product_id")
	if productIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"product_id is required"},
			"data":    nil,
		})
	}

	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"invalid product_id"},
			"data":    nil,
		})
	}

	// Get uploaded file
	file, err := c.FormFile("image")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"image file is required"},
			"data":    nil,
		})
	}

	// Validate file type
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/jpg":  true,
	}

	contentType := file.Header.Get("Content-Type")
	if !allowedTypes[contentType] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"only jpg and png files are allowed"},
			"data":    nil,
		})
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"file size must be less than 5MB"},
			"data":    nil,
		})
	}

	// Verify product exists and belongs to user's store
	product, err := h.productUsecase.GetProduct(uint(productID))
	if err != nil || product == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  false,
			"message": "Product not found",
			"errors":  []string{"product does not exist"},
			"data":    nil,
		})
	}

	if product.TokoID != storeID {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  false,
			"message": "Unauthorized",
			"errors":  []string{"you can only upload images for your own products"},
			"data":    nil,
		})
	}

	// Create uploads directory if it doesn't exist
	uploadDir := "./uploads/products"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"failed to create upload directory"},
			"data":    nil,
		})
	}

	// Generate unique filename
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("product_%d_%d%s", productID, time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, filename)

	// Save file
	if err := c.SaveFile(file, filePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to upload image",
			"errors":  []string{"failed to save file"},
			"data":    nil,
		})
	}

	// Update product with image URL
	// imageURL := filepath.ToSlash(filePath)
	// Note: ImageURL field not available in current entity structure
	// TODO: Add image storage if needed

	if _, err := h.productUsecase.UpdateProduct(uint(productID), storeID, product); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  false,
			"message": "Failed to update product image",
			"errors":  []string{err.Error()},
			"data":    nil,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  true,
		"message": "Image uploaded successfully",
		"errors":  nil,
		"data": fiber.Map{
			"product_id": productID,
		},
	})
}

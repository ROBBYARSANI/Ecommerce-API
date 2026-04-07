package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/robby/ecommerce-api/internal/config"
	"github.com/robby/ecommerce-api/internal/delivery/http/handler"
	"github.com/robby/ecommerce-api/internal/delivery/http/middleware"
	"github.com/robby/ecommerce-api/internal/entity"
	externalRepo "github.com/robby/ecommerce-api/internal/repository/external"
	mysqlRepo "github.com/robby/ecommerce-api/internal/repository/mysql"
	"github.com/robby/ecommerce-api/internal/seeder"
	"github.com/robby/ecommerce-api/internal/usecase"
)

func main() {
	cfg := config.Load()

	dsn := cfg.DSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(
		&entity.User{},
		&entity.Store{},
		&entity.Address{},
		&entity.Category{},
		&entity.Product{},
		&entity.Transaction{},
		&entity.DetailTransaksi{},
		&entity.ProductLog{},
		&entity.Province{},
		&entity.City{},
		&entity.District{},
	); err != nil {
		log.Fatalf("failed to automigrate: %v", err)
	}

	// Seed wilayah Indonesia data
	if err := seeder.SeedWilayahIndonesia(db); err != nil {
		log.Fatalf("failed to seed wilayah indonesia: %v", err)
	}

	// Dependency injection
	userRepo := mysqlRepo.NewUserRepository(db)
	storeRepo := mysqlRepo.NewStoreRepository(db)
	addressRepo := mysqlRepo.NewAddressRepository(db)
	categoryRepo := mysqlRepo.NewCategoryRepository(db)
	productRepo := mysqlRepo.NewProductRepository(db)
	transactionRepo := mysqlRepo.NewTransactionRepository(db)

	userUsecase := usecase.NewUserUsecase(userRepo, storeRepo, cfg.JWTSecret)
	storeUsecase := usecase.NewStoreUsecase(storeRepo)
	addressUsecase := usecase.NewAddressUsecase(addressRepo)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	productUsecase := usecase.NewProductUsecase(productRepo)
	transactionUsecase := usecase.NewTransactionUsecase(transactionRepo, productRepo)

	// External API Repository & Usecase
	wilayahRepo := externalRepo.NewWilayahRepository()
	wilayahUsecase := usecase.NewWilayahUsecase(wilayahRepo)

	authHandler := handler.NewAuthHandler(userUsecase)
	userHandler := handler.NewUserHandler(userUsecase)
	addressHandler := handler.NewAddressHandler(addressUsecase)
	storeHandler := handler.NewStoreHandler(storeUsecase)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)
	productHandler := handler.NewProductHandler(productUsecase)
	transactionHandler := handler.NewTransactionHandler(transactionUsecase)
	provcityHandler := handler.NewProvcityHandler(db)
	wilayahHandler := handler.NewWilayahHandler(wilayahUsecase)

	app := fiber.New()

	v1 := app.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.Post("/register", authHandler.Register)
			auth.Post("/login", authHandler.Login)
		}

		// Category routes (public)
		v1.Get("/category", categoryHandler.ListCategories)
		v1.Get("/category/:id", categoryHandler.GetCategory)

		// Product routes (public)
		v1.Get("/product", productHandler.ListProducts)
		v1.Get("/product/:id", productHandler.GetProduct)

		// Province/City routes (public)
		provcity := v1.Group("/provcity")
		{
			provcity.Get("/listprovincies", provcityHandler.ListProvinces)
			provcity.Get("/listcities/:prov_id", provcityHandler.ListCities)
			provcity.Get("/detailprovince/:prov_id", provcityHandler.DetailProvince)
			provcity.Get("/detailcity/:city_id", provcityHandler.DetailCity)
		}

		// Wilayah routes (public) - EMSIFA API endpoints for address service
		wilayah := v1.Group("/wilayah")
		{
			wilayah.Get("/provinces", wilayahHandler.GetProvinces)
			wilayah.Get("/provinces/:province_id/cities", wilayahHandler.GetCities)
			wilayah.Get("/cities/:city_id/districts", wilayahHandler.GetDistricts)
		}

		// Protected routes (require token header)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// User routes
			user := protected.Group("/user")
			{
				user.Get("", userHandler.GetProfile)
				user.Put("", userHandler.UpdateProfile)

				// Address routes (moved to /user/alamat)
				alamat := user.Group("/alamat")
				{
					alamat.Get("", addressHandler.ListAddresses)
					alamat.Post("", addressHandler.CreateAddress)
					alamat.Get("/:id", addressHandler.GetAddress)
					alamat.Put("/:id", addressHandler.UpdateAddress)
					alamat.Delete("/:id", addressHandler.DeleteAddress)
				}
			}

			// Store routes (renamed to /toko)
			toko := protected.Group("/toko")
			{
				toko.Get("/my", storeHandler.GetMyStore)
				toko.Get("", storeHandler.ListStores)
				toko.Get("/:id_store", storeHandler.GetStore)
				toko.Put("/:id_store", storeHandler.UpdateStore)
			}

			// Product routes (protected CRUD)
			product := protected.Group("/product")
			{
				product.Post("", productHandler.CreateProduct)
				product.Put("/:id", productHandler.UpdateProduct)
				product.Delete("/:id", productHandler.DeleteProduct)
				product.Post("/upload", productHandler.UploadProductImage)
			}

			// Category routes (protected CRUD - admin only for create/update/delete)
			category := protected.Group("/category")
			{
				category.Post("", middleware.AdminOnly(), categoryHandler.CreateCategory)
				category.Put("/:id", middleware.AdminOnly(), categoryHandler.UpdateCategory)
				category.Delete("/:id", middleware.AdminOnly(), categoryHandler.DeleteCategory)
			}

			// Transaction routes (renamed to /trx)
			trx := protected.Group("/trx")
			{
				trx.Get("", transactionHandler.ListTransactions)
				trx.Post("", transactionHandler.CreateTransaction)
				trx.Get("/:id", transactionHandler.GetTransaction)
			}
		}
	}

	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

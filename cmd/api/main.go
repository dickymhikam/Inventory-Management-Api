package main

import (
	"inventory-api/internal/config"
	"inventory-api/internal/database"
	"inventory-api/internal/handler"
	"inventory-api/internal/repository/implementations"
	"inventory-api/internal/router"
	"inventory-api/internal/service"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.OpenConnection(cfg)
	if err != nil {
		log.Fatal(err)
	} 

	// Repository
	userRepository := implementations.NewUserRepository(db)
	categoryRepository := implementations.NewCategoryRepository(db)
	productRepository := implementations.NewProductRepository(db)
	movementRepository := implementations.NewMovementRepository(db)

	// service 
	userService := service.NewUserService(db, userRepository)
	categoryService := service.NewCategoryService(db, categoryRepository)
	productService := service.NewProductService(db, productRepository)
	movementService := service.NewMovementService(db, movementRepository) 

	// Handler
	userHandler := handler.NewUserHandler(*userService)
	categoryHandler := handler.NewCategoryHandler(*categoryService)
	productHandler := handler.NewProductHandler(*productService)
	movementHandler := handler.NewMovementHandler(*movementService)

	mux := router.NewRouter(
		userHandler,
		productHandler,
		categoryHandler,
		movementHandler,
	)

	server := &http.Server{
		Addr: ":3000",
		Handler: mux,
	}

	log.Println("server running on http://localhost:3000")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
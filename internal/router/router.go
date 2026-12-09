package router

import (
	"inventory-api/internal/handler"
	"net/http"
)

func NewRouter(
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	categoryHandler *handler.CategoryHandler,
	movementHandler *handler.MovementHandler,
) *http.ServeMux {
	
	mux := http.NewServeMux()

	// User Route
	mux.HandleFunc("POST /users", userHandler.CreateUser) 
	mux.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)
	mux.HandleFunc("GET /users/{id}", userHandler.FindByIDUser)
	mux.HandleFunc("GET /users/search", userHandler.FindByEmailUser)

	// Category Route
	mux.HandleFunc("POST /categories", categoryHandler.CreateCategory)
	mux.HandleFunc("PUT /categories/{id}", categoryHandler.UpdateCategory)
	mux.HandleFunc("DELETE /categories/{id}", categoryHandler.DeleteCategory)
	mux.HandleFunc("GET /categories/{id}", categoryHandler.FindByIDCategory)
	mux.HandleFunc("GET /categories", categoryHandler.FindAllCategory)
	
	// Category Route
	mux.HandleFunc("POST /product", productHandler.CreateProduct)
	mux.HandleFunc("PUT /product/{id}", productHandler.UpdateProduct)
	mux.HandleFunc("DELETE /product/{id}", productHandler.DeleteProduct)
	mux.HandleFunc("GET /product/{id}", productHandler.FindByIDProduct)
	mux.HandleFunc("GET /product", productHandler.FindAllProduct)

	// Category Route
	mux.HandleFunc("POST /movement", movementHandler.CreateMovement)
	mux.HandleFunc("PUT /movement/{id}", movementHandler.UpdateMovement)
	mux.HandleFunc("DELETE /movement/{id}", movementHandler.DeleteMovement)
	mux.HandleFunc("GET /movement/{id}", movementHandler.FindByIDMovement)
	mux.HandleFunc("GET /movement", movementHandler.FindAllMovement)

	return mux
}
package router

import (
	"inventory-api/internal/handler"
	"net/http"
)

func NewRouter(
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	categoryHandler *handler.CategoryHandler,
) *http.ServeMux {
	
	mux := http.NewServeMux()

	// User Route
	mux.HandleFunc("POST /users", userHandler.CreateUser) 
	mux.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)
	mux.HandleFunc("GET /users/{id}", userHandler.FindByIDUser)
	mux.HandleFunc("GET /users/search", userHandler.FindByEmailUser)


	return mux
}
package handler

import (
	"encoding/json"
	"errors"
	"inventory-api/internal/model"
	"inventory-api/internal/service"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

type CategoryHandler struct {
  categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler  {
	return &CategoryHandler{
		categoryService: categoryService,
	}
}

func (handler *CategoryHandler) CreateCategory(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var category model.Categories	

	err := json.NewDecoder(request.Body).Decode(&category)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	err = handler.categoryService.SaveCategory(
		request.Context(),
		&category,
	)

	if err != nil {
		http.Error(writer, "Failed to Create Category", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message": "Category created successfully",
		"data" : category,
	})
}

func (handler *CategoryHandler) UpdateCategory(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var category model.Categories

	categoryID, err := strconv.ParseUint(request.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(writer, "Invalid Category ID", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(request.Body).Decode(&category)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	category.ID = categoryID

	err = handler.categoryService.UpdateCategory(
		request.Context(),
		&category,
	)
	if err != nil {
		http.Error(writer, "Invalid to update category", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message": "Category Successfully to Update",
		"data": category,
	})
}

func (handler *CategoryHandler) DeleteCategory(
	writer http.ResponseWriter,
	request *http.Request,
) {
	var category model.Categories

	categoryID, err := strconv.ParseUint(request.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(writer, "Invalid Category ID", http.StatusBadRequest)
		return 
	}

	err = json.NewDecoder(request.Body).Decode(category)
	if err != nil {
		http.Error(writer, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	category.ID = categoryID

	err = handler.categoryService.DeleteCategory(
		request.Context(),
		&category,
	)
	if err != nil {
		http.Error(writer, "Invalid Deleted Category", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message": "Category Successfully to Delete",
		"data" : category,
	})
}

func (handler *CategoryHandler) FindByIDCategory(
	writer http.ResponseWriter,
	request *http.Request,
) {
	categoryID, err := strconv.ParseUint(request.PathValue("id"),10, 64)
	if err != nil {
		http.Error(writer, "Invalid Product ID", http.StatusBadRequest)
	}

	category, err := handler.categoryService.FindByIDCategory(
		request.Context(),
		categoryID,
	)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(writer, "Category Not Found", http.StatusNotFound)
		}
		http.Error(writer, "Invalid to get Category", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Successfully Found ID",
		"data": category,
	})
}


func (handler *CategoryHandler) FindAllCategory(
	writer http.ResponseWriter,
	request *http.Request,
) {
	category, err := handler.categoryService.FindAllCategory(
		request.Context(),
	)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(writer, "Category Not Found", http.StatusNotFound)
		}
		http.Error(writer, "Invalid to get Category", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	json.NewEncoder(writer).Encode(map[string]interface{}{
		"message" : "Successfully get Category",
		"data": category,
	})
}
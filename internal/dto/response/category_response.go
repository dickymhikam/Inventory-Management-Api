package response

import (
	"inventory-api/internal/model"
	"time"
)

type CategoryResponse struct {
	ID          uint64 `json:"ID"`
	Name        string `json:"name"`
	Description string `json:"Description"`
	CreatedAt    time.Time `json:"CreatedAt"`
	Product     []ProductCategoryResponse `json:"Product"`
}

type ProductCategoryResponse struct {
    ID         uint64  `json:"ID"`
    CategoryID uint64  `json:"CategoryID"`
    Name       string  `json:"Name"`
    Price      float64 `json:"Price"`
    Stock      int     `json:"Stock"`
}

func CategoryResponseDTO(category *model.Categories) CategoryResponse {
    products := make([]ProductCategoryResponse, 0, len(category.Product))

    for _, product := range category.Product {
        products = append(products, ProductCategoryResponse{
            ID:         product.ID,
            CategoryID: product.CategoryID,
            Name:       product.Name,
            Price:      product.Price,
            Stock:      product.Stock,
        })
    }

    return CategoryResponse{
        ID:          category.ID,
        Name:        category.Name,
        Description: category.Description,
        CreatedAt:   category.CreatedAt,
        Product:     products,
    }
}

func CategoryResponses(categories []*model.Categories) []CategoryResponse {
    responses := make([]CategoryResponse, 0, len(categories))

    for _, category := range categories {
        responses = append(responses, CategoryResponseDTO(category))
    }

    return responses
}
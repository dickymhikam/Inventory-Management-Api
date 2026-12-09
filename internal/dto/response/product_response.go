package response

import (
	"inventory-api/internal/model"
	"time"
)

type ProductResponseDTO struct {
	ID         uint64           `json:"ID"`
	CategoryID uint64           `json:"CategoryID"`
	Name       string           `json:"Name"`
	Price      float64          `json:"Price"`
	Stock      int              `json:"Stock"`
	CreatedAt  time.Time        `json:"CreatedAt"`
	Category   CategoryDetailResponse `json:"Category"`
}

type CategoryDetailResponse struct {
    ID          uint64    `json:"ID"`
    Name        string    `json:"Name"`
    Description string    `json:"Description"`
    CreatedAt   time.Time `json:"CreatedAt"`
}


func ProductResponse(product *model.Products) ProductResponseDTO {
    return ProductResponseDTO{
        ID:         product.ID,
        CategoryID: product.CategoryID,
        Name:       product.Name,
        Price:      product.Price,
        Stock:      product.Stock,
        CreatedAt:  product.CreatedAt,
        Category: CategoryDetailResponse{
            ID:          product.Category.ID,
            Name:        product.Category.Name,
            Description: product.Category.Description,
            CreatedAt:   product.Category.CreatedAt,
        },
    }
}


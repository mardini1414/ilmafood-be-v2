package dto

import (
	"ilmafood/internal/model"
)

type CreateOrUpdateProductRequest struct {
	Name        string         `json:"name" binding:"required,min=3,max=255"`
	Description string         `json:"description" binding:"required"`
	Discount    int            `json:"discount" binding:"gte=0,lte=100"`
	Price       int            `json:"price" binding:"required,gt=0"`
	Category    model.Category `json:"category" binding:"required,oneof=FOOD BEVERAGE"`
	Images      []*string      `json:"images" binding:"required,dive"`
}

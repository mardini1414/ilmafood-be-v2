package product

import (
	"errors"
	"ilmafood/internal/dto"
	"ilmafood/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (r *repository) GetById(id uuid.UUID) (dto.ProductResponse, error) {
	product := model.Product{}
	err := r.db.Preload("Images").Take(&product, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.ProductResponse{}, err
	}

	return toProductResponse(product), nil
}

func toProductResponse(product model.Product) dto.ProductResponse {
	images := make([]string, 0, len(product.Images))
	for _, img := range product.Images {
		images = append(images, img.URL)
	}

	return dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Discount:    product.Discount,
		Price:       product.Price,
		Category:    string(product.Category),
		Images:      images,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

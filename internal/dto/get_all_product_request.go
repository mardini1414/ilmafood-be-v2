package dto

import "ilmafood/internal/model"

type GetAllProductRequest struct {
	Name                     string
	Category                 model.Category
	DiscountGreaterThanEqual int
	Pagination               Pagination
}

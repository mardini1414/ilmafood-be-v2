package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
)

func (s *service) Create(req dto.CreateOrUpdateProductRequest) (model.Product, error) {
	return s.repo.Create(req)
}

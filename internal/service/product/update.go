package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
	"ilmafood/pkg"
	"net/http"

	"github.com/google/uuid"
)

func (s *service) Update(req dto.CreateOrUpdateProductRequest, id uuid.UUID) (model.Product, error) {

	if _, err := s.repo.GetById(id); err != nil {
		return model.Product{}, pkg.NewHttpError(http.StatusNotFound, "Product not found", err)
	}

	product, err := s.repo.Update(req, id)

	if err != nil {
		return product, pkg.NewHttpError(http.StatusInternalServerError, "Failed update product", err)
	}

	return product, nil
}

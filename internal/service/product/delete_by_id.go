package product

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"

	"github.com/google/uuid"
)

func (s *service) DeleteById(id uuid.UUID) (dto.ProductResponse, error) {
	product, err := s.repo.GetById(id)

	if err != nil {
		return product, pkg.NewHttpError(http.StatusNotFound, "product not found", err)
	}

	s.repo.DeleteById(id)

	return product, nil
}

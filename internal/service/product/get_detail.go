package product

import (
	"ilmafood/internal/dto"

	"github.com/google/uuid"
)

func (s *service) GetDetail(id uuid.UUID) (dto.ProductResponse, error) {
	return s.repo.GetById(id)
}

package product

import "ilmafood/internal/dto"

func (s *service) GetAll(req dto.GetAllProductRequest) ([]dto.GetAllProductResponse, dto.Pagination) {
	return s.repo.GetAll(req)
}

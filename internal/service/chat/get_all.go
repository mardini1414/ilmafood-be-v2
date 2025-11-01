package chat

import "ilmafood/internal/dto"

func (s *service) GetAll(req dto.GetAllChatRequest) ([]dto.GetChatResponse, dto.Pagination) {
	return s.repo.GetAll(req)
}

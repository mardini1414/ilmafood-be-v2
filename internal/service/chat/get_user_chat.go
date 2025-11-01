package chat

import "ilmafood/internal/dto"

func (s *service) GetUserChat(req dto.Pagination) ([]dto.GetUserChatResponse, dto.Pagination) {
	return s.repo.GetUserChat(req)
}

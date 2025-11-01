package chat

import (
	"encoding/json"
	"ilmafood/internal/dto"
)

func (s *service) Create(req dto.CreateChatRequest) (dto.GetChatResponse, error) {
	chat, err := s.repo.Create(req)

	if err != nil {
		return dto.GetChatResponse{}, err
	}

	bytes, err := json.Marshal(chat)

	if err != nil {
		return dto.GetChatResponse{}, err
	}

	s.hub.SendToUser(req.ReceiverID, bytes)
	return chat, nil
}

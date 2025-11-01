package chat

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
)

func (r *repository) Create(req dto.CreateChatRequest) (dto.GetChatResponse, error) {
	model := model.Chat{
		Message:    req.Message,
		SenderID:   req.SenderID,
		ReceiverID: req.ReceiverID,
		ProductID:  req.ProductID,
	}

	var chat dto.GetChatResponse

	if err := r.db.Create(&model).Scan(&chat).Error; err != nil {
		return chat, err
	}

	return chat, nil
}

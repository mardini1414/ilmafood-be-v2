package chat

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
	"ilmafood/pkg"

	"github.com/google/uuid"
)

func (r *repository) GetAll(req dto.GetAllChatRequest) ([]dto.GetChatResponse, dto.Pagination) {
	var count int64
	var chat model.Chat

	var chats []dto.GetChatResponse

	query := r.db.Model(&chat)

	if req.SenderID != uuid.Nil && req.ReceiverID != uuid.Nil {
		query.Where(model.Chat{SenderID: req.SenderID, ReceiverID: req.ReceiverID}).Or(model.Chat{SenderID: req.ReceiverID, ReceiverID: req.SenderID})
	}

	query.Count(&count)
	query.Scopes(pkg.Paginate(req.Pagination)).Order("created_at DESC").Find(&chats)

	paginateResponse := dto.Pagination{
		Page:  int(req.Pagination.Page),
		Size:  req.Pagination.Size,
		Total: count,
	}

	return chats, paginateResponse
}

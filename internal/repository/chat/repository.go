package chat

import (
	"ilmafood/internal/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IRepository interface {
	Create(req dto.CreateChatRequest) (dto.GetChatResponse, error)
	GetAll(req dto.GetAllChatRequest) ([]dto.GetChatResponse, dto.Pagination)
	GetUserChat(req dto.Pagination) ([]dto.GetUserChatResponse, dto.Pagination)
	Read(senderID uuid.UUID, receiverID uuid.UUID) error
	IsUnreadedExists(senderID *uuid.UUID, receiverID uuid.UUID) (bool, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) IRepository {
	return &repository{
		db: db,
	}
}

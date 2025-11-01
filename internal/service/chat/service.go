package chat

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/repository/chat"
	"ilmafood/internal/websocket"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type IService interface {
	Create(req dto.CreateChatRequest) (dto.GetChatResponse, error)
	GetAll(req dto.GetAllChatRequest) ([]dto.GetChatResponse, dto.Pagination)
	GetUserChat(req dto.Pagination) ([]dto.GetUserChatResponse, dto.Pagination)
	Read(senderID uuid.UUID, ctx *gin.Context) error
	IsUnreadedExists(senderID *uuid.UUID, ctx *gin.Context) (bool, error)
}

type service struct {
	repo chat.IRepository
	hub  *websocket.Hub
}

func NewService(repo chat.IRepository, hub *websocket.Hub) IService {
	return &service{
		repo: repo,
		hub:  hub,
	}
}

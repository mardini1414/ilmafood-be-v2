package chat

import (
	"ilmafood/internal/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s *service) Read(senderID uuid.UUID, ctx *gin.Context) error {
	user, _ := ctx.Get("user")
	userId := user.(*dto.UserResponse).ID
	return s.repo.Read(senderID, userId)
}

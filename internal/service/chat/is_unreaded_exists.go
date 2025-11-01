package chat

import (
	"ilmafood/internal/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s *service) IsUnreadedExists(senderID *uuid.UUID, ctx *gin.Context) (bool, error) {
	user, _ := ctx.Get("user")
	userId := user.(*dto.UserResponse).ID
	return s.repo.IsUnreadedExists(senderID, userId)
}

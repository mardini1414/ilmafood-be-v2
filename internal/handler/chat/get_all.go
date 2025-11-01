package chat

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) GetAll(ctx *gin.Context) {

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "page must number", nil))
		return
	}

	size, err := strconv.Atoi(ctx.DefaultQuery("size", "10"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "size must number", nil))
		return
	}

	senderID, err := uuid.Parse(ctx.Query("sender_id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
		return
	}

	receiverID, err := uuid.Parse(ctx.Query("receiver_id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
		return
	}

	req := dto.GetAllChatRequest{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Pagination: dto.Pagination{
			Page: page,
			Size: size,
		},
	}

	chats, paginate := h.service.GetAll(req)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data:    chats,
		Meta:    paginate,
	})
}

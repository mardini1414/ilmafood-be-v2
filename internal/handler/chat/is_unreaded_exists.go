package chat

import (
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) IsUnreadedExists(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Query("sender_id"))

	var senderID *uuid.UUID

	if err != nil {
		senderID = nil
	} else {
		senderID = &id
	}

	exists, _ := h.service.IsUnreadedExists(senderID, ctx)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data: gin.H{
			"is_unreaded_exists": exists,
		},
	})
}

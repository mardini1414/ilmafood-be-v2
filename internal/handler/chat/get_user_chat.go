package chat

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *handler) GetUserChat(ctx *gin.Context) {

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

	req := dto.Pagination{
		Page: page,
		Size: size,
	}

	chats, paginate := h.service.GetUserChat(req)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data:    chats,
		Meta:    paginate,
	})
}

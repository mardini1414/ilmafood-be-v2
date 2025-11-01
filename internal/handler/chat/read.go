package chat

import (
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) Read(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
		return
	}

	go h.service.Read(id, ctx)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Message: "success read message",
	})
}

package product

import (
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) GetDetail(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
		return
	}

	product, err := h.service.GetDetail(id)

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusNotFound, "product not found", err))
		return
	}

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data:    product,
	})

}

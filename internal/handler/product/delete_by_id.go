package product

import (
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) DeleteById(ctx *gin.Context) {

	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
	}

	product, err := h.service.DeleteById(id)

	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Message: "success delete product",
		Data:    product.Name,
	})
}

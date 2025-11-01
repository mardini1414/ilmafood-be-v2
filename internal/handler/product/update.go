package product

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *handler) Update(ctx *gin.Context) {
	req := dto.CreateOrUpdateProductRequest{}
	err := ctx.ShouldBind(&req)

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid request body", err))
		return
	}

	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid uuid", err))
		return
	}

	product, err := h.service.Update(req, id)

	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Message: "success update product",
		Data:    product.Name,
	})
}

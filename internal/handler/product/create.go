package product

import (
	"ilmafood/internal/dto"
	"ilmafood/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handler) Create(ctx *gin.Context) {
	req := dto.CreateOrUpdateProductRequest{}
	err := ctx.ShouldBind(&req)

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "invalid request body", err))
		return
	}

	product, _ := h.service.Create(req)

	ctx.JSON(http.StatusCreated, pkg.APIResponse{
		Success: true,
		Message: "success",
		Data:    product.Name,
	})
}

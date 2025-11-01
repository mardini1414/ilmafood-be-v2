package product

import (
	"ilmafood/internal/dto"
	"ilmafood/internal/model"
	"ilmafood/pkg"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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

	discountGreaterThanEqual, err := strconv.Atoi(ctx.DefaultQuery("discount_greather_than_equal", "0"))

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "discount must number", nil))
		return
	}

	req := dto.GetAllProductRequest{
		Name:                     ctx.Query("name"),
		Category:                 model.Category(ctx.Query("category")),
		DiscountGreaterThanEqual: discountGreaterThanEqual,
		Pagination: dto.Pagination{
			Page: page,
			Size: size,
		},
	}

	products, paginate := h.service.GetAll(req)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data:    products,
		Meta:    paginate,
	})
}

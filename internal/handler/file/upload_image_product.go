package file

import (
	"ilmafood/pkg"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func (h *handler) UploadImageProduct(ctx *gin.Context) {
	image, err := ctx.FormFile("image")
	maxSize := int64(2 * 1024 * 1024)

	if err != nil {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "image can't empty", nil))
		return
	}

	contenType := image.Header.Get("content-type")

	if image.Size > maxSize {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "image can't more than 2 MB", nil))
		return
	}

	if !strings.HasPrefix(contenType, "image") {
		ctx.Error(pkg.NewHttpError(http.StatusBadRequest, "image must type image", nil))
		return
	}

	imageUrl := h.service.UploadImage(image)

	ctx.JSON(http.StatusOK, pkg.APIResponse{
		Success: true,
		Data: gin.H{
			"image_url": imageUrl,
		},
	})
}

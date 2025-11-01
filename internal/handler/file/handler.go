package file

import (
	"ilmafood/internal/config"
	"ilmafood/internal/middleware"
	"ilmafood/internal/service/file"

	"github.com/gin-gonic/gin"
)

type handler struct {
	api     *gin.RouterGroup
	service file.IService
	cfg     *config.Config
}

func NewHandler(api *gin.RouterGroup, service file.IService, cfg *config.Config) *handler {
	return &handler{
		api:     api,
		service: service,
		cfg:     cfg,
	}
}

func (h *handler) RouteList() {
	file := h.api.Group("file/upload").Use(middleware.JWTAuthMiddleware(h.cfg), middleware.AdminMiddleware())
	{
		file.POST("image/product", h.UploadImageProduct)
	}
}

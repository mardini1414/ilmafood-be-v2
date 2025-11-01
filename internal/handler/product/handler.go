package product

import (
	"ilmafood/internal/config"
	"ilmafood/internal/middleware"
	"ilmafood/internal/service/product"

	"github.com/gin-gonic/gin"
)

type handler struct {
	api     *gin.RouterGroup
	service product.IService
	cfg     *config.Config
}

func NewHandler(api *gin.RouterGroup, service product.IService, cfg *config.Config) *handler {
	return &handler{
		api:     api,
		service: service,
		cfg:     cfg,
	}
}

func (h *handler) RouteList() {
	product := h.api.Group("products")
	{
		product.GET("", h.GetAll)
		product.GET(":id", h.GetDetail)
		product.Use(middleware.JWTAuthMiddleware(h.cfg), middleware.AdminMiddleware())
		{
			product.POST("", h.Create)
			product.PUT(":id", h.Update)
			product.DELETE(":id", h.DeleteById)
		}
	}
}

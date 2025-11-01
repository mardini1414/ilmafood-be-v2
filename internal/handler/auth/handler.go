package auth

import (
	"ilmafood/internal/service/auth"

	"github.com/gin-gonic/gin"
)

type handler struct {
	api     *gin.RouterGroup
	service auth.IService
}

func NewHandler(api *gin.RouterGroup, service auth.IService) *handler {
	return &handler{
		api:     api,
		service: service,
	}
}

func (h *handler) RouteList() {
	product := h.api.Group("auth")
	{
		product.POST("login", h.Login)
	}
}

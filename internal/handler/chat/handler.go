package chat

import (
	"ilmafood/internal/config"
	"ilmafood/internal/middleware"
	"ilmafood/internal/service/chat"

	"github.com/gin-gonic/gin"
)

type handler struct {
	api     *gin.RouterGroup
	service chat.IService
	cfg     *config.Config
}

func NewHandler(api *gin.RouterGroup, service chat.IService, cfg *config.Config) *handler {
	return &handler{
		api:     api,
		service: service,
		cfg:     cfg,
	}
}

func (h *handler) RouteList() {
	chat := h.api.Group("chats")
	{
		chat.Use(middleware.JWTAuthMiddleware(h.cfg))
		{
			chat.GET("", h.GetAll)
			chat.POST("", h.Create)
			chat.GET("/users", h.GetUserChat)
			chat.PUT("/reads/:id", h.Read)
			chat.GET("/unreaded/exists", h.IsUnreadedExists)
		}
	}
}

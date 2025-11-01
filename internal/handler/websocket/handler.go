package websocket

import (
	"ilmafood/internal/config"
	"ilmafood/internal/websocket"

	"github.com/gin-gonic/gin"
)

type handler struct {
	rg  *gin.RouterGroup
	cfg *config.Config
	hub *websocket.Hub
}

func NewHandler(rg *gin.RouterGroup, cfg *config.Config, hub *websocket.Hub) *handler {
	return &handler{
		rg:  rg,
		cfg: cfg,
		hub: hub,
	}
}

func (h *handler) RouteList() {
	h.rg.GET("/ws", func(ctx *gin.Context) {
		websocket.ServeWs(h.hub, ctx)
	})
}

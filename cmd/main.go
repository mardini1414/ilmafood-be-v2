package main

import (
	"fmt"
	"ilmafood/internal/config"
	"ilmafood/internal/database"
	"ilmafood/internal/handler/auth"
	"ilmafood/internal/handler/chat"
	"ilmafood/internal/handler/file"
	"ilmafood/internal/handler/product"
	"ilmafood/internal/handler/websocket"
	"ilmafood/internal/middleware"
	chatRepo "ilmafood/internal/repository/chat"
	productRepo "ilmafood/internal/repository/product"
	userRepo "ilmafood/internal/repository/user"
	authService "ilmafood/internal/service/auth"
	chatService "ilmafood/internal/service/chat"
	fileService "ilmafood/internal/service/file"
	productService "ilmafood/internal/service/product"
	ws "ilmafood/internal/websocket"
	"ilmafood/pkg"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	db := pkg.LoadDB(cfg)
	minioClient := pkg.LoadMinio(cfg)

	database.Migrate(db)
	database.InitData(db)

	hub := ws.NewHub()

	r := gin.Default()
	r.Use(middleware.CorsMiddleware())
	r.Use(middleware.ErrorHandler())

	// Repository
	productRepo := productRepo.NewRepository(db)
	userRepo := userRepo.NewRepository(db)
	chatRepo := chatRepo.NewRepository(db)

	// Service
	authService := authService.NewService(userRepo, cfg)
	productService := productService.NewService(productRepo)
	fileService := fileService.NewService(minioClient, cfg)
	chatService := chatService.NewService(chatRepo, hub)

	// websocket
	ws := websocket.NewHandler(r.Group("/"), cfg, hub)
	ws.RouteList()
	go hub.Run()

	// Handler
	apiV1 := r.Group("/api/v1")

	auth := auth.NewHandler(apiV1, authService)
	auth.RouteList()

	product := product.NewHandler(apiV1, productService, cfg)
	product.RouteList()

	file := file.NewHandler(apiV1, fileService, cfg)
	file.RouteList()

	chat := chat.NewHandler(apiV1, chatService, cfg)
	chat.RouteList()

	addr := fmt.Sprintf(":%s", cfg.Port)
	r.Run(addr)
}

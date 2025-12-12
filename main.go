package main

import (
	"log"

	"e-commerce-api/config"
	"e-commerce-api/internal/app/handler"
	"e-commerce-api/internal/app/repository"
	"e-commerce-api/internal/app/service"
	"e-commerce-api/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Setup()

	app := gin.Default()

	userRepo := repository.NewUserRepository(config.DB)
	userService := service.NewUserService(userRepo, cfg)
	userHandler := handler.NewUserHandler(userService)

	productRepo := repository.NewProductRepository(config.DB)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	orderRepo := repository.NewOrderRepository(config.DB)
	orderService := service.NewOrderService(orderRepo, userRepo, productRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	router.SetupRouter(app, userHandler, productHandler, orderHandler, cfg)

	port := cfg.AppPort
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	log.Fatal(app.Run(":" + port))
}

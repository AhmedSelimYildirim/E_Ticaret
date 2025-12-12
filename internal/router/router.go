package router

import (
	"net/http"

	"e-commerce-api/config"
	"e-commerce-api/internal/app/handler"
	"e-commerce-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	app *gin.Engine,
	userHandler handler.UserHandler,
	productHandler handler.ProductHandler,
	orderHandler handler.OrderHandler,
	cfg *config.AppConfig,
) {
	// JWT Middleware'ini Config'ten gelen Secret ile oluşturma
	authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

	api := app.Group("/api/v1")

	// 1. Açık Erişim Rotaları (Public Access)
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Pong! ✅ Server & DB are working."})
	})

	// Kimlik Doğrulama Rotaları
	auth := api.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login", userHandler.Login)
	}

	// Ürün Listeleme (Genellikle herkese açıktır)
	api.GET("/products", productHandler.GetAllProducts)
	api.GET("/products/:id", productHandler.GetProductByID)

	// 2. Korumalı Rotalar (Protected Access - JWT Required)

	// Kullanıcı, Sipariş ve Sepet İşlemleri
	userProtected := api.Group("/")
	userProtected.Use(authMiddleware)
	{
		// Kullanıcı İşlemleri
		userProtected.GET("/profile", userHandler.GetProfile)
		userProtected.PUT("/users", userHandler.UpdateUser)
		userProtected.DELETE("/users/:id", userHandler.DeleteUser) // Admin veya kendi hesabını silme

		// Sipariş İşlemleri
		userProtected.POST("/orders", orderHandler.CreateOrder)
		userProtected.GET("/orders", orderHandler.GetOrdersByUserID) // Kullanıcının kendi siparişleri
	}

	// Yönetici Rotaları (Admin Protected - Ek bir yetkilendirme middleware'i eklenebilir)
	adminProtected := api.Group("/")
	adminProtected.Use(authMiddleware /*, middleware.AdminCheck()*/)
	{
		// Ürün Yönetimi
		adminProtected.POST("/products", productHandler.CreateProduct)
		adminProtected.PUT("/products/:id", productHandler.UpdateProduct)
		adminProtected.DELETE("/products/:id", productHandler.DeleteProduct)

		// Sipariş Yönetimi
		adminProtected.GET("/orders/all", orderHandler.GetAllOrders) // Tüm siparişleri listele
		adminProtected.PUT("/orders/:id/status", orderHandler.UpdateOrderStatus)
	}
}

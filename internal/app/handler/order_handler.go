package handler

import (
	"e-commerce-api/internal/app/service"
	"e-commerce-api/viewmodel"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler interface {
	CreateOrder(c *gin.Context)
	GetOrdersByUserID(c *gin.Context)
	GetAllOrders(c *gin.Context)      // Admin
	UpdateOrderStatus(c *gin.Context) // Admin
}

type orderHandlerImpl struct {
	orderService service.OrderService
}

func NewOrderHandler(s service.OrderService) OrderHandler {
	return &orderHandlerImpl{orderService: s}
}

func (h *orderHandlerImpl) CreateOrder(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Yetkilendirme hatası"})
		return
	}

	var req viewmodel.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz istek verisi"})
		return
	}

	order, err := h.orderService.CreateOrder(userID.(uint), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, order)
}

func (h *orderHandlerImpl) GetOrdersByUserID(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Yetkilendirme hatası"})
		return
	}

	orders, err := h.orderService.GetOrdersByUserID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Siparişler çekilemedi"})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *orderHandlerImpl) GetAllOrders(c *gin.Context) {
	orders, err := h.orderService.GetAllOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Tüm siparişler listelenemedi"})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *orderHandlerImpl) UpdateOrderStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz ID formatı"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz istek verisi (status alanı gerekli)"})
		return
	}

	order, err := h.orderService.UpdateOrderStatus(uint(id), req.Status)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

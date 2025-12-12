package service

import (
	"e-commerce-api/internal/app/repository"
	"e-commerce-api/internal/model"
	"e-commerce-api/viewmodel"
	"errors"
	"fmt"
)

type OrderService interface {
	CreateOrder(userID uint, req *viewmodel.OrderCreateRequest) (*viewmodel.OrderResponse, error)
	GetOrdersByUserID(userID uint) ([]viewmodel.OrderResponse, error)
	GetAllOrders() ([]viewmodel.OrderResponse, error)
	UpdateOrderStatus(orderID uint, status string) (*viewmodel.OrderResponse, error)
}

type orderServiceImpl struct {
	orderRepo   repository.OrderRepository
	userRepo    repository.UserRepository
	productRepo repository.ProductRepository
}

func NewOrderService(orepo repository.OrderRepository, urepo repository.UserRepository, prepo repository.ProductRepository) OrderService {
	return &orderServiceImpl{
		orderRepo:   orepo,
		userRepo:    urepo,
		productRepo: prepo,
	}
}

// CreateOrder: Sipariş oluşturma (Stok kontrolü ve düşüşü içerir)
func (s *orderServiceImpl) CreateOrder(userID uint, req *viewmodel.OrderCreateRequest) (*viewmodel.OrderResponse, error) {

	// 1. Stok Kontrolü ve OrderItem oluşturma
	var orderItems []model.Cart
	var totalAmount float64

	for _, itemReq := range req.Items {
		product, err := s.productRepo.GetProductByID(itemReq.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil || product.StockQuantity < itemReq.Quantity {
			return nil, errors.New(fmt.Sprintf("Ürün ID %d için stok yetersiz veya bulunamadı", itemReq.ProductID))
		}

		// Stok düşüşünü simüle et (Bu, genellikle repository transaction içinde yapılmalıdır!)
		product.StockQuantity -= itemReq.Quantity
		if err := s.productRepo.UpdateProduct(product); err != nil {
			return nil, errors.New("stok güncellenemedi")
		}

		// OrderItem (Cart modeli) oluşturma
		orderItems = append(orderItems, model.Cart{
			UserID:          userID,
			ProductID:       itemReq.ProductID,
			Quantity:        itemReq.Quantity,
			PriceAtPurchase: product.Price,
		})
		totalAmount += product.Price * float64(itemReq.Quantity)
	}

	// 2. Sipariş modelini oluşturma
	order := &model.Order{
		UserID:          userID,
		TotalAmount:     totalAmount,
		ShippingAddress: req.ShippingAddress,
		Status:          "Processing", // Varsayılan durum
		OrderItems:      orderItems,
	}

	// 3. Siparişi kaydetme
	if err := s.orderRepo.CreateOrder(order); err != nil {
		return nil, err
	}

	// Yanıt için Siparişi OrderItems ile birlikte çekme
	return s.convertOrderModelToResponse(order.ID)
}

// convertOrderModelToResponse (Yardımcı fonksiyon, implementasyon atlandı)
func (s *orderServiceImpl) convertOrderModelToResponse(id uint) (*viewmodel.OrderResponse, error) {
	// Bu kısım, Order modelini çekip viewmodel.OrderResponse'a dönüştürür.
	// OrderRepository.GetOrderByID(id) çağrılmalıdır.
	return &viewmodel.OrderResponse{}, nil
}

// Diğer servis metodları (Get, GetAll, Update) ...
func (s *orderServiceImpl) GetOrdersByUserID(userID uint) ([]viewmodel.OrderResponse, error) {
	// Implementasyon Repository'yi çağırır ve DTO'ya dönüştürür
	return nil, nil
}

func (s *orderServiceImpl) GetAllOrders() ([]viewmodel.OrderResponse, error) {
	// Implementasyon Repository'yi çağırır ve DTO'ya dönüştürür
	return nil, nil
}

func (s *orderServiceImpl) UpdateOrderStatus(orderID uint, status string) (*viewmodel.OrderResponse, error) {
	// Implementasyon Order'ı bulur, status'u günceller ve kaydeder
	return nil, nil
}

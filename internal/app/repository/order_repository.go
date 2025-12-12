package repository

import (
	"e-commerce-api/internal/model"
	"errors"

	"gorm.io/gorm"
)

type OrderRepository interface {
	CreateOrder(order *model.Order) error
	GetOrderByID(id uint) (*model.Order, error)
	GetOrdersByUserID(userID uint) ([]model.Order, error)
	GetAllOrders() ([]model.Order, error)
	UpdateOrder(order *model.Order) error
}

type orderRepositoryImpl struct {
	DB *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepositoryImpl{DB: db}
}

// CreateOrder: Sipariş ve ona bağlı olan OrderItems (Cart kayıtları) aynı transaction içinde oluşturulmalıdır.
func (r *orderRepositoryImpl) CreateOrder(order *model.Order) error {
	// GORM, ilişkili OrderItems'ı (Cart) da otomatik kaydeder (Has Many ilişkisi)
	return r.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Create(order).Error
	})
}

// GetOrderByID: Siparişin kalemleriyle birlikte çekilmesi
func (r *orderRepositoryImpl) GetOrderByID(id uint) (*model.Order, error) {
	var order model.Order
	if err := r.DB.Preload("OrderItems").First(&order, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepositoryImpl) GetOrdersByUserID(userID uint) ([]model.Order, error) {
	var orders []model.Order
	err := r.DB.Where("user_id = ?", userID).Preload("OrderItems").Find(&orders).Error
	return orders, err
}

func (r *orderRepositoryImpl) GetAllOrders() ([]model.Order, error) {
	var orders []model.Order
	err := r.DB.Preload("OrderItems").Find(&orders).Error
	return orders, err
}

func (r *orderRepositoryImpl) UpdateOrder(order *model.Order) error {
	// Sadece temel order alanlarını güncellemek için
	return r.DB.Save(order).Error
}

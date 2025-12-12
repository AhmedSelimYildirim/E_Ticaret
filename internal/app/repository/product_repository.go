package repository

import (
	"e-commerce-api/internal/model"
	"errors"

	"gorm.io/gorm"
)

type ProductRepository interface {
	CreateProduct(product *model.Product) error
	GetProductByID(id uint) (*model.Product, error)
	GetAllProducts() ([]model.Product, error)
	UpdateProduct(product *model.Product) error
	DeleteProduct(id uint) error
}

type productRepositoryImpl struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepositoryImpl{DB: db}
}

func (r *productRepositoryImpl) CreateProduct(product *model.Product) error {
	return r.DB.Create(product).Error
}

func (r *productRepositoryImpl) GetProductByID(id uint) (*model.Product, error) {
	var product model.Product
	if err := r.DB.Preload("Category").First(&product, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (r *productRepositoryImpl) GetAllProducts() ([]model.Product, error) {
	var products []model.Product
	err := r.DB.Preload("Category").Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) UpdateProduct(product *model.Product) error {
	return r.DB.Save(product).Error
}

func (r *productRepositoryImpl) DeleteProduct(id uint) error {
	return r.DB.Delete(&model.Product{}, id).Error
}

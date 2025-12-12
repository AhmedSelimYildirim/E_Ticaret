package service

import (
	"e-commerce-api/internal/app/repository"
	"e-commerce-api/internal/model"
	"e-commerce-api/viewmodel"
	"errors"
)

type ProductService interface {
	CreateProduct(req *viewmodel.ProductCreateRequest) (*viewmodel.ProductResponse, error)
	GetProductByID(id uint) (*viewmodel.ProductResponse, error)
	GetAllProducts() ([]viewmodel.ProductResponse, error)
	UpdateProduct(id uint, req *viewmodel.ProductCreateRequest) (*viewmodel.ProductResponse, error)
	DeleteProduct(id uint) error
}

type productServiceImpl struct {
	productRepo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productServiceImpl{productRepo: repo}
}

func (s *productServiceImpl) CreateProduct(req *viewmodel.ProductCreateRequest) (*viewmodel.ProductResponse, error) {
	product := &model.Product{
		Name:          req.Name,
		Description:   req.Description,
		Price:         req.Price,
		StockQuantity: req.StockQuantity,
		CategoryID:    req.CategoryID,
		Images:        req.Images,
	}
	if err := s.productRepo.CreateProduct(product); err != nil {
		return nil, err
	}

	// Yanıt için modeli tekrar çekip döndürebiliriz
	return s.GetProductByID(product.ID)
}

func (s *productServiceImpl) GetProductByID(id uint) (*viewmodel.ProductResponse, error) {
	product, err := s.productRepo.GetProductByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("ürün bulunamadı")
	}

	return &viewmodel.ProductResponse{
		BaseResponse:  viewmodel.BaseResponse{ID: product.ID, CreatedAt: product.CreatedAt, UpdatedAt: product.UpdatedAt},
		Name:          product.Name,
		Description:   product.Description,
		Price:         product.Price,
		StockQuantity: product.StockQuantity,
		CategoryID:    product.CategoryID,
		Images:        product.Images,
	}, nil
}

func (s *productServiceImpl) GetAllProducts() ([]viewmodel.ProductResponse, error) {
	products, err := s.productRepo.GetAllProducts()
	if err != nil {
		return nil, err
	}

	var responses []viewmodel.ProductResponse
	for _, p := range products {
		responses = append(responses, viewmodel.ProductResponse{
			BaseResponse:  viewmodel.BaseResponse{ID: p.ID, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt},
			Name:          p.Name,
			Price:         p.Price,
			StockQuantity: p.StockQuantity,
		})
	}
	return responses, nil
}

func (s *productServiceImpl) UpdateProduct(id uint, req *viewmodel.ProductCreateRequest) (*viewmodel.ProductResponse, error) {
	product, err := s.productRepo.GetProductByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("güncellenecek ürün bulunamadı")
	}

	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.StockQuantity = req.StockQuantity
	product.CategoryID = req.CategoryID
	product.Images = req.Images

	if err := s.productRepo.UpdateProduct(product); err != nil {
		return nil, err
	}

	return s.GetProductByID(id)
}

func (s *productServiceImpl) DeleteProduct(id uint) error {
	return s.productRepo.DeleteProduct(id)
}

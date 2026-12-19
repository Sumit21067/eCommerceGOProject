package service

import (
	"errors"

	"ecommerce-go/internal/model"
	"ecommerce-go/internal/repository"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetAllProducts() ([]model.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) CreateProduct(p model.Product) (model.Product, error) {
	// Business Validation Rules
	if p.Name == "" {
		return model.Product{}, errors.New("product name is required")
	}
	if p.PriceCents <= 0 {
		return model.Product{}, errors.New("price must be greater than zero")
	}
	if p.Stock < 0 {
		return model.Product{}, errors.New("stock cannot be negative")
	}

	return s.repo.Create(p)
}

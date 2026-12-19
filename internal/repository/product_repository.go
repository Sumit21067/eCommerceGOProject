package repository

import (
	"gorm.io/gorm"

	"ecommerce-go/internal/model"
)

// 1. Interface: Still the exact same contract!
type ProductRepository interface {
	GetAll() ([]model.Product, error)
	Create(product model.Product) (model.Product, error)
}

// 2. GORM Implementation
type gormProductRepo struct {
	db *gorm.DB
}

func NewGormProductRepository(db *gorm.DB) ProductRepository {
	return &gormProductRepo{db: db}
}

func (r *gormProductRepo) GetAll() ([]model.Product, error) {
	var products []model.Product
	// GORM translates this into: SELECT * FROM products;
	err := r.db.Find(&products).Error
	return products, err
}

func (r *gormProductRepo) Create(p model.Product) (model.Product, error) {
	// GORM translates this into: INSERT INTO products (...) VALUES (...);
	// and automatically fills in p.ID, p.CreatedAt, and p.UpdatedAt!
	err := r.db.Create(&p).Error
	return p, err
}

package repository

import (
	"gorm.io/gorm"

	"ecommerce-go/internal/model"
)

// 1. Interface: Defines what user storage actions we need
type UserRepository interface {
	Create(user model.User) (model.User, error)
	FindByEmail(email string) (model.User, error)
}

// 2. GORM Implementation
type gormUserRepo struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) UserRepository {
	return &gormUserRepo{db: db}
}

func (r *gormUserRepo) Create(user model.User) (model.User, error) {
	err := r.db.Create(&user).Error
	return user, err
}

func (r *gormUserRepo) FindByEmail(email string) (model.User, error) {
	var user model.User
	// GORM translates this into: SELECT * FROM users WHERE email = ? LIMIT 1;
	err := r.db.Where("email = ?", email).First(&user).Error
	return user, err
}

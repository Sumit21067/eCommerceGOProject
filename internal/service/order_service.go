package service

import (
	"errors"

	"ecommerce-go/internal/model"
	"ecommerce-go/internal/repository"
)

type OrderService struct {
	repo repository.OrderRepository
}

func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

// PlaceOrder validates cart items and triggers the atomic checkout transaction
func (s *OrderService) PlaceOrder(userID uint, items []repository.CheckoutItemInput) (model.Order, error) {
	if len(items) == 0 {
		return model.Order{}, errors.New("order must contain at least one item")
	}

	// Merge duplicate product IDs if the user sent the same product twice in one checkout
	merged := make(map[uint]int)
	for _, item := range items {
		if item.ProductID == 0 {
			return model.Order{}, errors.New("invalid product_id")
		}
		if item.Quantity <= 0 {
			return model.Order{}, errors.New("quantity must be at least 1")
		}
		merged[item.ProductID] += item.Quantity
	}

	var cleanItems []repository.CheckoutItemInput
	for productID, qty := range merged {
		cleanItems = append(cleanItems, repository.CheckoutItemInput{
			ProductID: productID,
			Quantity:  qty,
		})
	}

	return s.repo.CreateOrderWithTransaction(userID, cleanItems)
}

// GetMyOrders returns all past orders belonging to the logged-in user
func (s *OrderService) GetMyOrders(userID uint) ([]model.Order, error) {
	return s.repo.GetByUserID(userID)
}

package service

import (
	"testing"

	"ecommerce-go/internal/model"
	"ecommerce-go/internal/repository"
)

type mockOrderRepo struct{}

func (m *mockOrderRepo) CreateOrderWithTransaction(userID uint, items []repository.CheckoutItemInput) (model.Order, error) {
	return model.Order{ID: 1, UserID: userID, Status: "confirmed"}, nil
}

func (m *mockOrderRepo) GetByUserID(userID uint) ([]model.Order, error) {
	return []model.Order{{ID: 1, UserID: userID, Status: "confirmed"}}, nil
}

func TestOrderService_PlaceOrderValidation(t *testing.T) {
	svc := NewOrderService(&mockOrderRepo{})

	// 1. Empty items slice should fail
	_, err := svc.PlaceOrder(1, []repository.CheckoutItemInput{})
	if err == nil {
		t.Fatal("expected error when placing order with no items, got nil")
	}

	// 2. Zero or negative quantity should fail
	_, err = svc.PlaceOrder(1, []repository.CheckoutItemInput{{ProductID: 1, Quantity: 0}})
	if err == nil {
		t.Fatal("expected error for zero quantity item, got nil")
	}

	// 3. Valid item should succeed
	order, err := svc.PlaceOrder(1, []repository.CheckoutItemInput{{ProductID: 1, Quantity: 2}})
	if err != nil {
		t.Fatalf("unexpected error placing valid order: %v", err)
	}
	if order.Status != "confirmed" {
		t.Errorf("expected order status 'confirmed', got '%s'", order.Status)
	}
}

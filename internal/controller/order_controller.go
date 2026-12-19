package controller

import (
	"encoding/json"
	"net/http"

	"ecommerce-go/internal/middleware"
	"ecommerce-go/internal/repository"
	"ecommerce-go/internal/service"
)

type OrderController struct {
	service *service.OrderService
}

func NewOrderController(svc *service.OrderService) *OrderController {
	return &OrderController{service: svc}
}

type checkoutRequest struct {
	Items []struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	} `json:"items"`
}

// POST /api/v1/orders (Protected by AuthMiddleware)
func (c *OrderController) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	// 1. Read user_id stored by AuthMiddleware
	userID, ok := r.Context().Value(middleware.UserIDKey).(uint)
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	// 2. Decode JSON cart items
	var req checkoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON format"}`, http.StatusBadRequest)
		return
	}

	var items []repository.CheckoutItemInput
	for _, item := range req.Items {
		items = append(items, repository.CheckoutItemInput{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	// 3. Execute checkout transaction
	order, err := c.service.PlaceOrder(userID, items)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

// GET /api/v1/orders (Protected by AuthMiddleware)
func (c *OrderController) GetMyOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uint)
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	orders, err := c.service.GetMyOrders(userID)
	if err != nil {
		http.Error(w, `{"error":"failed to fetch orders"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

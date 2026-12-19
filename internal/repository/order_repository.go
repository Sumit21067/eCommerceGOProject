package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ecommerce-go/internal/model"
)

// CheckoutItemInput holds the product ID and quantity requested by the user
type CheckoutItemInput struct {
	ProductID uint
	Quantity  int
}

type OrderRepository interface {
	CreateOrderWithTransaction(userID uint, items []CheckoutItemInput) (model.Order, error)
	GetByUserID(userID uint) ([]model.Order, error)
}

type gormOrderRepo struct {
	db *gorm.DB
}

func NewGormOrderRepository(db *gorm.DB) OrderRepository {
	return &gormOrderRepo{db: db}
}

func (r *gormOrderRepo) CreateOrderWithTransaction(userID uint, items []CheckoutItemInput) (model.Order, error) {
	var targetOrder model.Order

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Check if this user already has an active 'confirmed' order (lock it to prevent race conditions)
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Preload("Items").
			Where("user_id = ? AND status = ?", userID, "confirmed").
			Order("created_at desc").
			First(&targetOrder).Error

		isNewOrder := false
		if errors.Is(err, gorm.ErrRecordNotFound) {
			isNewOrder = true
			targetOrder = model.Order{
				UserID:     userID,
				TotalCents: 0,
				Status:     "confirmed",
			}
			if err := tx.Create(&targetOrder).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		// 2. Process each requested product: lock stock, deduct stock, and merge into targetOrder
		var addedCents int64

		for _, item := range items {
			var product model.Product

			// Lock the product row
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, item.ProductID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("product ID %d not found", item.ProductID)
				}
				return err
			}

			// Check available stock
			if product.Stock < item.Quantity {
				return fmt.Errorf("insufficient stock for '%s' (available: %d, requested: %d)",
					product.Name, product.Stock, item.Quantity)
			}

			// Deduct stock
			product.Stock -= item.Quantity
			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			lineCost := product.PriceCents * int64(item.Quantity)
			addedCents += lineCost

			// 3. Check if this product is already in the user's existing order
			foundExistingItem := false
			if !isNewOrder {
				for i := range targetOrder.Items {
					if targetOrder.Items[i].ProductID == product.ID {
						targetOrder.Items[i].Quantity += item.Quantity
						targetOrder.Items[i].PriceCents = product.PriceCents
						if err := tx.Save(&targetOrder.Items[i]).Error; err != nil {
							return err
						}
						foundExistingItem = true
						break
					}
				}
			}

			// If not already in the order, insert a new OrderItem row
			if !foundExistingItem {
				newItem := model.OrderItem{
					OrderID:    targetOrder.ID,
					ProductID:  product.ID,
					Quantity:   item.Quantity,
					PriceCents: product.PriceCents,
				}
				if err := tx.Create(&newItem).Error; err != nil {
					return err
				}
				targetOrder.Items = append(targetOrder.Items, newItem)
			}
		}

		// 4. Update the order's total price
		targetOrder.TotalCents += addedCents
		return tx.Save(&targetOrder).Error
	})

	return targetOrder, err
}

func (r *gormOrderRepo) GetByUserID(userID uint) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.Preload("Items").Where("user_id = ?", userID).Order("created_at desc").Find(&orders).Error
	return orders, err
}

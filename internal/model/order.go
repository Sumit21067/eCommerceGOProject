package model

import "time"

// Order represents a customer's checkout order
type Order struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	UserID     uint        `gorm:"not null;index" json:"user_id"`
	TotalCents int64       `gorm:"not null" json:"total_cents"`
	Status     string      `gorm:"size:50;default:'confirmed'" json:"status"`
	Items      []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	CreatedAt  time.Time   `json:"created_at"`
}

// OrderItem represents each individual product inside an Order
type OrderItem struct {
	ID         uint  `gorm:"primaryKey" json:"id"`
	OrderID    uint  `gorm:"not null;index" json:"order_id"`
	ProductID  uint  `gorm:"not null" json:"product_id"`
	Quantity   int   `gorm:"not null" json:"quantity"`
	PriceCents int64 `gorm:"not null" json:"price_cents"`
}

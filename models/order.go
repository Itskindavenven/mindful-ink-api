package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	OrderNumber   string     `gorm:"uniqueIndex;not null" json:"order_number"`
	BuyerEmail    string     `gorm:"not null" json:"buyer_email"`
	TotalAmount   float64    `json:"total_amount"`
	Status        string     `gorm:"default:'CREATED'" json:"status"`
	PayPalOrderID string     `gorm:"uniqueIndex" json:"paypal_order_id"`
	PaidAt        *time.Time `json:"paid_at"`
	Items         []OrderItem
}

type OrderItem struct {
	gorm.Model
	OrderID   uint    `json:"order_id"`
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

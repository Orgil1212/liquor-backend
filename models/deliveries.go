package models

import "time"

// Delivery represents a delivery record in the database
type Delivery struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	OrderID         uint      `json:"order_id"`
	UserID          uint      `json:"user_id"`
	DeliveryAddress string    `json:"delivery_address"`
	DeliveryStatus  string    `json:"delivery_status"`
	EstimatedTime   time.Time `json:"estimated_time"`
	CreatedAt       time.Time `json:"created_at"`
	IsDelivered     bool      `json:"is_delivered"`
}

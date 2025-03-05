package models

import "time"

// 📝 Захиалгын модел
type Order struct {
	ID         uint        `json:"id" gorm:"primaryKey"`
	UserID     uint        `json:"user_id"`
	TotalPrice float64     `json:"total_price"`
	Status     string      `json:"status" gorm:"default:Pending"`
	CreatedAt  time.Time   `json:"created_at"`
	OrderItems []OrderItem `json:"order_items" gorm:"foreignKey:OrderID"`
}

// 📦 Захиалсан бүтээгдэхүүний модел
type OrderItem struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	OrderID   uint `json:"order_id"`
	ProductID uint `json:"product_id"`
	Quantity  uint `json:"quantity"`
}

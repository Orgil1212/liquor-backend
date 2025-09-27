package models

import "time"

// 📝 Захиалгын модел
type Order struct {
	ID            uint        `json:"id"`
	UserID        uint        `json:"user_id"`
	Total         float64     `json:"total"`
	TotalPrice    float64     `json:"total_price"` // Added TotalPrice field
	Status        string      `json:"status"`
	CreatedAt     time.Time   `json:"created_at"`
	Items         []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	OrderItems    []OrderItem `json:"order_items" gorm:"foreignKey:OrderID"`
	PaymentMethod string      `json:"payment_method"`
}

// 📦 Захиалсан бүтээгдэхүүний модел
type OrderItem struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	OrderID     uint    `json:"order_id"`
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"` // ⚡️ Заавал нэмсэн байх ёстой!
	Quantity    uint    `json:"quantity"`
	Price       float64 `json:"price"`
}

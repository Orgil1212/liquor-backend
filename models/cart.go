package models

import "gorm.io/gorm"

// 🛒 Сагсны модел
type Cart struct {
	gorm.Model
	UserID    uint   `json:"user_id" gorm:"not null"`                               // 🆔 Хэрэглэгчийн ID
	ProductID uint   `json:"product_id" gorm:"not null"`                            // 🛍 Бүтээгдэхүүний ID
	Quantity  uint   `json:"quantity" gorm:"not null;default:1;check:quantity > 0"` // 🔢 Тоо ширхэг
	Image     string `json:"image"`                                                 // ✅ Зураг нэмсэн
}
type CartItem struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	UserID    uint    `json:"user_id"`
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

func (CartItem) TableName() string {
	return "cart" // ← Чиний database дээр яг хүснэгтийн нэр
}

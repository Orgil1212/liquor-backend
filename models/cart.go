package models

import "gorm.io/gorm"

// 🛒 Сагсны модел
type Cart struct {
	gorm.Model
	UserID    uint `json:"user_id" gorm:"not null"`                               // 🆔 Хэрэглэгчийн ID
	ProductID uint `json:"product_id" gorm:"not null"`                            // 🛍 Бүтээгдэхүүний ID
	Quantity  uint `json:"quantity" gorm:"not null;default:1;check:quantity > 0"` // 🔢 Тоо ширхэг
}

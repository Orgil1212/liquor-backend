package models

import (
	"time"
)

// Барааны төрөл (Category) модель
type Category struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	Image       string  `json:"image"`
	CategoryID  uint    `json:"category_id"`
	Category    string  `json:"category"` // category.description орж ирнэ
}
type Product struct {
	ID          uint    `gorm:"primaryKey"`
	Name        string  `gorm:"not null"`
	Price       float64 `gorm:"not null"`
	Image       string  `json:"image"`
	Description string
	CategoryID  uint
	Category    Category `gorm:"foreignKey:CategoryID"` // Бүтээгдэхүүний төрөл
	CreatedAt   time.Time
	Discount    int  `json:"discount"`
	IsFeatured  bool `json:"is_featured"` // ✅ шинэ талбар
}

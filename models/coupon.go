package models

import "time"

type Coupon struct {
	ID                 uint      `json:"id"`
	Code               string    `json:"code"`
	DiscountPercentage float64   `json:"discount_percentage"`
	MaxUses            int       `json:"max_uses"`
	ExpiresAt          time.Time `json:"expires_at"` // 🔁 string хэлбэрээр авна
	CreatedAt          time.Time `json:"created_at"` // Added CreatedAt field
}

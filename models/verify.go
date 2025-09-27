package models

import "time"

type Verify struct {
	ID                  uint   `gorm:"primaryKey"`
	Email               string `gorm:"unique"`
	Password            string
	MagicToken          string `gorm:"size:255"`
	MagicTokenExpiresAt time.Time
}

// Example usage of the verify struct
func NewVerify(token string, expiresAt time.Time) Verify {
	return Verify{
		MagicToken:          token,
		MagicTokenExpiresAt: expiresAt,
	}
}

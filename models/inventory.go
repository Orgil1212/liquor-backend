package models

import "time"

type Inventory struct {
	ID             uint      `json:"id"`
	ProductID      uint      `json:"product_id"`
	SupplierID     uint      `json:"supplier_id"`
	Quantity       int       `json:"quantity"`
	RestockDate    time.Time `json:"restock_date"`    // 🛠 tag устгасан
	ExpirationDate time.Time `json:"expiration_date"` // 🛠 tag устгасан
	Status         string    `json:"status"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
}

func (Inventory) TableName() string {
	return "inventory" // <-- яг Postgres дэх хүснэгтийн нэр
}

package models

type Supplier struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	ContactInfo string `json:"contact_info"`
	Address     string `json:"address"`
	CreatedAt   string `json:"created_at"`
}

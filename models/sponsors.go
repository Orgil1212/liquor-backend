package models

type Sponsor struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	LogoURL string `json:"logo_url"`
	Image   string `json:"image"`
}

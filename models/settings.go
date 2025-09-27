package models

type Settings struct {
	SiteName     string `json:"site_name"`
	LogoURL      string `json:"logo_url"`
	Description  string `json:"description"`
	ContactEmail string `json:"contact_email"`
	SiteAddress  string `json:"site_address"`
}

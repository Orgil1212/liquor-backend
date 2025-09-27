package models

type UserSetting struct {
	ID          uint   `gorm:"primaryKey"`
	UserID      uint   `gorm:"not null"`
	SiteAddress string `gorm:"size:255"`
}

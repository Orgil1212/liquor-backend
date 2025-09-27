package models

import (
	"liquor-store/config"
	"time"
)

type Notification struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	Message   string    `json:"message"`
	Type      string    `json:"type"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// 🆕 Заавал TableName нэм
func (Notification) TableName() string {
	return "notifications"
}

func DeleteNotificationsByUserID(userID uint) error {
	return config.DB.Where("user_id = ?", userID).Delete(&Notification{}).Error
}

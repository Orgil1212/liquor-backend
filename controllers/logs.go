package controllers

import (
	"liquor-store/config"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 🧾 Нэвтрэлтийн лог Struct
type LoginLog struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	IP        string    `json:"ip"`
	Status    string    `json:"status"` // success | fail
	CreatedAt time.Time `json:"created_at"`
}

// 🛠 Админ үйлдлийн лог Struct
type AdminActionLog struct {
	ID        uint      `json:"id"`
	AdminName string    `json:"admin_name"`
	Action    string    `json:"action"`
	Target    string    `json:"target"` // target user/email/section
	CreatedAt time.Time `json:"created_at"`
}

// ✅ Нэвтрэлтийн лог авах
func GetLoginLogs(c *gin.Context) {
	var logs []LoginLog
	if err := config.DB.Table("login_logs").Order("created_at desc").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Нэвтрэлтийн лог татаж чадсангүй"})
		return
	}
	c.JSON(http.StatusOK, logs)
}

// ✅ Админ үйлдлийн лог авах
func GetAdminActionLogs(c *gin.Context) {
	var logs []AdminActionLog
	if err := config.DB.Table("admin_action_logs").Order("created_at desc").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Админ үйлдлийн лог татаж чадсангүй"})
		return
	}
	c.JSON(http.StatusOK, logs)
}

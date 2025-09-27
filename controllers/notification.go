package controllers

import (
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetNotifications(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// JWT middleware-ээс context-д хадгалсан user ID-г авах
	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	var notifs []models.Notification
	if err := db.Where("user_id = ?", uid).Order("created_at DESC").Find(&notifs).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	c.JSON(200, notifs)
}
func CreateNotification(c *gin.Context) {
	var input models.Notification

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input", "details": err.Error()})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create notification", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, input)
}

func MarkNotificationRead(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")

	var notif models.Notification
	if err := db.First(&notif, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Мэдэгдэл олдсонгүй"})
		return
	}

	notif.IsRead = true
	db.Save(&notif)
	c.JSON(http.StatusOK, notif)
}

func MarkAllRead(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID := c.Query("user_id")

	if err := db.Model(&models.Notification{}).Where("user_id = ?", userID).Update("is_read", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Бүгдийг уншсан гэж тэмдэглэх үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Бүх мэдэгдлийг уншсан гэж тэмдэглэлээ"})
}

func DeleteNotification(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")

	if err := db.Delete(&models.Notification{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Устгах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Мэдэгдлийг амжилттай устгалаа"})
}
func DeleteAllNotifications(c *gin.Context) {
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id шаардлагатай"})
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id буруу байна"})
		return
	}

	// 🚨 Зөв GORM query
	err = config.DB.Where("user_id = ?", userID).Delete(&models.Notification{}).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Бүх мэдэгдэл амжилттай устгалаа"})
}

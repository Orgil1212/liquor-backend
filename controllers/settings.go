// controllers/settings.go
package controllers

import (
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 🔍 Сайт тохиргоог авах
func GetSiteSettings(c *gin.Context) {
	var settings models.Settings
	if err := config.DB.First(&settings).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Сайт тохиргоо олдсонгүй"})
		return
	}
	c.JSON(http.StatusOK, settings)
}

// ✏️ Сайт тохиргоог шинэчлэх
func UpdateSiteSettings(c *gin.Context) {
	var input models.Settings
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Мэдээлэл буруу байна"})
		return
	}

	var settings models.Settings
	if err := config.DB.First(&settings).Error; err != nil {
		// Хэрвээ тохиргоо байхгүй бол шинэ үүсгэнэ
		if createErr := config.DB.Create(&input).Error; createErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Тохиргоо хадгалахад алдаа гарлаа"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Тохиргоо шинээр үүсгэгдлээ"})
		return
	}

	// Байгаа тохиргоог шинэчлэх
	settings.SiteName = input.SiteName
	settings.LogoURL = input.LogoURL
	settings.Description = input.Description
	settings.ContactEmail = input.ContactEmail
	settings.SiteAddress = input.SiteAddress

	if err := config.DB.Save(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Шинэчлэх үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Тохиргоо амжилттай шинэчлэгдлээ"})
}

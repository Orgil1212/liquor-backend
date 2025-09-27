package controllers

import (
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ✅ Хэрэглэгчдийн жагсаалт авах
func GetAllUsers(c *gin.Context) {
	var users []models.User
	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Хэрэглэгчдийн жагсаалт авахад алдаа гарлаа"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// 🛠 Хэрэглэгчийн эрх (role) шинэчлэх
func UpdateUserRole(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Role string `json:"role"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Буруу хүсэлт"})
		return
	}

	if input.Role != "user" && input.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role нь 'user' эсвэл 'admin' байх ёстой"})
		return
	}

	if err := config.DB.Model(&models.User{}).Where("id = ?", id).Update("role", input.Role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Role шинэчлэхэд алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Хэрэглэгчийн эрх шинэчлэгдлээ"})
}

// ❌ Хэрэглэгч устгах
func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Хэрэглэгч устгахад алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Хэрэглэгч амжилттай устлаа"})
}

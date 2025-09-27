package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models" // 📌 Санамсаргүй тоо үүсгэх сан
	"liquor-store/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestMagicLink(c *gin.Context) {
	var input struct {
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil || input.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Имэйл шаардлагатай!"})
		return
	}

	// ✅ Хэрэглэгчийг олж авна
	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Имэйл бүртгэлгүй байна!"})
		return
	}

	// ✅ Token үүсгээд хадгална
	token := fmt.Sprintf("%x", time.Now().UnixNano())
	expiration := time.Now().Add(15 * time.Minute)

	user.MagicToken = token
	user.MagicTokenExpiresAt = expiration
	config.DB.Save(&user)

	// ✅ Имэйл илгээх
	link := fmt.Sprintf("http://localhost:3000/magic-login?token=%s", token)
	utils.SendMagicLinkEmail(user.Email, link)

	// ✅ Хариу буцаах
	c.JSON(http.StatusOK, gin.H{"message": "Magic login холбоос имэйл рүү илгээгдлээ!"})
}

func MagicLogin(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Токен байхгүй байна!"})
		return
	}

	var user models.User
	if err := config.DB.Where("magic_token = ?", token).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Хүчингүй токен!"})
		return
	}

	if time.Now().After(user.MagicTokenExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Токены хугацаа дууссан байна!"})
		return
	}

	// Token нэг удаагийн тул устгах
	user.MagicToken = ""
	config.DB.Save(&user)

	// JWT үүсгэх
	// Convert models.Verify to models.User
	convertedUser := models.User{
		ID:    user.ID,
		Email: user.Email,
		// Add other fields as necessary
	}

	tokenString, err := GenerateJWT(convertedUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "JWT үүсгэхэд алдаа гарлаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString, "message": "Амжилттай нэвтэрлээ!"})
}

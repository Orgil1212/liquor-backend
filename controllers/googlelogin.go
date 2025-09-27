package controllers

import (
	"context"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/idtoken"
)

func GoogleLogin(c *gin.Context) {
	var input struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token шаардлагатай"})
		return
	}

	// Token баталгаажуулах
	payload, err := idtoken.Validate(context.Background(), input.Token, "")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token баталгаажсангүй"})
		return
	}

	email := payload.Claims["email"].(string)
	name := payload.Claims["name"].(string)

	// Хэрэглэгч шалгах
	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		user = models.User{
			Email:    email,
			Name:     name,
			Verified: true,
		}
		config.DB.Create(&user)
	}

	// JWT үүсгэх
	tokenString, err := GenerateJWT(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "JWT үүсгэхэд алдаа гарлаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

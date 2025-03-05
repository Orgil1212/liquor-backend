package controllers

import (
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 📝 Захиалга үүсгэх API
func CreateOrder(c *gin.Context) {
	var request struct {
		UserID     uint               `json:"user_id"`
		TotalPrice float64            `json:"total_price"`
		Items      []models.OrderItem `json:"items"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// 📌 Шинэ захиалга үүсгэх
	order := models.Order{
		UserID:     request.UserID,
		TotalPrice: request.TotalPrice,
		Status:     "Pending",
		OrderItems: request.Items,
	}

	// 📌 Захиалгыг өгөгдлийн санд хадгалах
	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	// ✅ Захиалга амжилттай үүссэн
	c.JSON(http.StatusOK, gin.H{"message": "Order placed successfully", "order_id": order.ID})
}

package controllers

import (
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

// GetDeliveries retrieves all deliveries
func GetDeliveries(c *gin.Context) {
	var deliveries []models.Delivery
	if err := config.DB.Find(&deliveries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch deliveries"})
		return
	}
	c.JSON(http.StatusOK, deliveries)
}

// GetDeliveryById retrieves a specific delivery by ID
func GetDeliveryById(c *gin.Context) {
	id := c.Param("id")
	var delivery models.Delivery
	if err := config.DB.First(&delivery, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Delivery not found"})
		return
	}
	c.JSON(http.StatusOK, delivery)
}

// CreateDelivery creates a new delivery
// CreateDelivery creates a new delivery
func CreateDelivery(c *gin.Context) {
	var delivery models.Delivery
	if err := c.ShouldBindJSON(&delivery); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&delivery).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create delivery"})
		return
	}

	c.JSON(http.StatusOK, delivery)
}

// UpdateDelivery updates an existing delivery
func UpdateDelivery(c *gin.Context) {
	id := c.Param("id")
	var input models.Delivery
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	var delivery models.Delivery
	if err := config.DB.First(&delivery, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Delivery not found"})
		return
	}

	// Update delivery data
	if err := config.DB.Model(&delivery).Updates(input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update delivery"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Delivery updated successfully"})
}

// DeleteDelivery deletes a delivery by ID
func DeleteDelivery(c *gin.Context) {
	id := c.Param("id")

	var delivery models.Delivery
	if err := config.DB.First(&delivery, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Delivery not found"})
		return
	}

	// Delete the delivery
	if err := config.DB.Delete(&delivery).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete delivery"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Delivery deleted successfully"})
}

// CheckAdminRole middleware to ensure only admins can access the endpoint
func CheckAdminRole(c *gin.Context) {
	// Get the token from the Authorization header
	tokenString := c.GetHeader("Authorization")

	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Токен байхгүй байна!"})
		c.Abort()
		return
	}

	// Parse the token and check for admin role
	claims := &jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString[7:], claims, func(token *jwt.Token) (interface{}, error) {
		return []byte("your-secret-key"), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Хүчингүй токен!"})
		c.Abort()
		return
	}

	// Check if the user has the admin role
	role, ok := (*claims)["role"].(string)
	if !ok || role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Админ эрх шаардлагатай!"})
		c.Abort()
		return
	}

	// Continue with the request
	c.Next()
}

// Update Delivery Status to Delivered
// Update Delivery Status
func UpdateDeliveryStatus(c *gin.Context) {
	deliveryID := c.Param("id")

	// Retrieve the request body
	var requestData struct {
		IsDelivered bool `json:"is_delivered"`
	}
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	// Find the delivery in the database
	var delivery models.Delivery
	if err := config.DB.First(&delivery, deliveryID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Delivery not found"})
		return
	}

	// Update the delivery status
	delivery.IsDelivered = requestData.IsDelivered
	if err := config.DB.Save(&delivery).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating delivery status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Delivery status updated"})
}

package controllers

import (
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InvoiceItem struct {
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type InvoiceResponse struct {
	OrderID    uint          `json:"order_id"`
	UserID     uint          `json:"user_id"`
	TotalPrice float64       `json:"total_price"`
	Status     string        `json:"status"`
	CreatedAt  string        `json:"created_at"`
	Items      []InvoiceItem `json:"items"`
}

func GetOrderInvoice(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	orderID := c.Param("id")

	var order models.Order
	if err := db.Preload("Items").First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Захиалга олдсонгүй"})
		return
	}

	c.JSON(http.StatusOK, order)
}

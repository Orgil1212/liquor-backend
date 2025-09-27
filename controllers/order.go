package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"
	"strconv"

	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 📝 Захиалга үүсгэх API
func CreateOrder(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрэх шаардлагатай"})
		return
	}

	var userID uint
	switch v := userIDRaw.(type) {
	case float64:
		userID = uint(v)
	case int:
		userID = uint(v)
	case uint:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "userID төрлийн алдаа"})
		return
	}

	var input struct {
		Total           float64 `json:"total"`
		Discount        float64 `json:"discount"`
		DeliveryAddress string  `json:"delivery_address"`
		PaymentMethod   string  `json:"payment_method"`
		Cart            []struct {
			ProductID uint    `json:"product_id"`
			Quantity  int     `json:"quantity"`
			Price     float64 `json:"price"`
		} `json:"cart"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Оруулах мэдээлэл буруу байна: " + err.Error()})
		return
	}

	tx := config.DB.Begin()

	var calculatedTotal float64
	for _, item := range input.Cart {
		calculatedTotal += item.Price * float64(item.Quantity)
	}
	if input.Discount > 0 && input.Discount < calculatedTotal {
		calculatedTotal -= input.Discount
	}

	order := models.Order{
		UserID:        userID,
		Total:         input.Total,
		TotalPrice:    calculatedTotal,
		Status:        "pending",
		PaymentMethod: input.PaymentMethod,
	}

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгыг үүсгэхэд алдаа гарлаа"})
		return
	}

	for _, item := range input.Cart {
		var product models.Product
		if err := tx.First(&product, item.ProductID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("ID %d бүхий бүтээгдэхүүн олдсонгүй", item.ProductID)})
			return
		}

		orderItem := models.OrderItem{
			OrderID:     order.ID,
			ProductID:   product.ID,
			ProductName: product.Name,
			Quantity:    uint(item.Quantity),
			Price:       item.Price,
		}

		if err := tx.Create(&orderItem).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгын бараа хадгалахад алдаа гарлаа"})
			return
		}

		if err := tx.Model(&models.Inventory{}).
			Where("product_id = ? AND quantity >= ?", item.ProductID, item.Quantity).
			Update("quantity", gorm.Expr("quantity - ?", item.Quantity)).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Нөөц хасахад алдаа гарлаа"})
			return
		}
	}

	delivery := models.Delivery{
		OrderID:         order.ID,
		UserID:          order.UserID,
		DeliveryAddress: input.DeliveryAddress,
		DeliveryStatus:  "pending",
		IsDelivered:     false,
		EstimatedTime:   time.Now().Add(48 * time.Hour),
		CreatedAt:       time.Now(),
	}

	if err := tx.Create(&delivery).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Хүргэлтийн бүртгэл үүсгэхэд алдаа гарлаа"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"message":     "Захиалга амжилттай бүртгэгдлээ",
		"order_id":    order.ID,
		"total_price": order.TotalPrice,
	})
}

func GetOrderDetails(c *gin.Context) {
	id := c.Param("id")
	var order models.Order
	if err := config.DB.Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":    order.ID,
		"user_id":     order.UserID,
		"total_price": order.TotalPrice,
		"items":       order.Items,
	})
}

// 🛒 Хэрэглэгчийн бүх захиалгыг авах
func GetOrdersByUser(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Токеноос хэрэглэгч тодорхойлогдсонгүй"})
		return
	}

	userID, ok := userIDInterface.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id формат буруу байна"})
		return
	}

	var orders []models.Order
	if err := config.DB.Where("user_id = ?", userID).Preload("OrderItems").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгуудыг татахад алдаа гарлаа."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// ✏️ Захиалгын статус шинэчлэх (PATCH: /api/admin/orders/:id/status)
func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid data"})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Order not found"})
		return
	}

	order.Status = input.Status
	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update order status"})
		return
	}

	c.JSON(200, gin.H{"message": "Order status updated successfully"})
}

// ✅ GET /api/orders/:id - Захиалгын дэлгэрэнгүй (frontend хэрэглээнд)
func GetOrderForFrontend(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID буруу байна"})
		return
	}

	var order models.Order
	if err := config.DB.Preload("Items").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Захиалга олдсонгүй"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":    order.ID,
		"user_id":     order.UserID,
		"total_price": order.TotalPrice,
		"items":       order.Items,
	})
}

// 📋 Админ: Бүх захиалгуудыг татах
func GetAllOrders(c *gin.Context) {
	var orders []models.Order

	if err := config.DB.Preload("OrderItems").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгуудыг татахад алдаа гарлаа."})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// 👁️ Захиалгын дэлгэрэнгүй
func GetOrderById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID буруу байна"})
		return
	}

	var order models.Order
	if err := config.DB.
		Preload("OrderItems"). // ✅ энэ байх ёстой
		First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Захиалга олдсонгүй"})
		return
	}

	c.JSON(http.StatusOK, order)
}

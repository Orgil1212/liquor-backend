package controllers

import (
	"fmt"
	"liquor-store/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 🛒 Сагсанд бүтээгдэхүүн нэмэх
func AddToCart(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрэх шаардлагатай"})
		return
	}

	var userID int
	switch v := userIDRaw.(type) {
	case float64:
		userID = int(v)
	case int:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "userID төрлийн алдаа"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)

	var cartItem models.CartItem
	if err := c.ShouldBindJSON(&cartItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ✅ Давхардсан бол quantity нэмэгдэнэ
	err := db.Exec(`
		INSERT INTO carts (user_id, product_id, quantity)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, product_id)
		DO UPDATE SET quantity = carts.quantity + EXCLUDED.quantity
	`, userID, cartItem.ProductID, cartItem.Quantity).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсанд нэмэхэд алдаа гарлаа: " + err.Error()})
		return
	}

	// ✅ Шинэ сагс буцаах
	cart, err := GetCart(userID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсны шинэ мэдээллийг авч чадсангүй"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cart})
}

// 🗑️ Сагснаас бүтээгдэхүүн устгах
func RemoveFromCart(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрэх шаардлагатай"})
		return
	}

	var userID int
	switch v := userIDRaw.(type) {
	case float64:
		userID = int(v)
	case int:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "userID төрлийн алдаа"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	itemID := c.Param("id")
	if err := db.Exec("DELETE FROM carts WHERE user_id = ? AND product_id = ?", userID, itemID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Устгах үед алдаа гарлаа: " + err.Error()})
		return
	}

	cart, err := GetCart(userID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсны шинэ мэдээллийг авч чадсангүй"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cart})
}

// ♻️ Тоо хэмжээ шинэчлэх
func UpdateCart(c *gin.Context) {
	userID := c.MustGet("userID").(int)
	db := c.MustGet("db").(*gorm.DB)

	var cartItem models.CartItem
	if err := c.ShouldBindJSON(&cartItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Мэдээлэл буруу байна: " + err.Error()})
		return
	}

	if err := db.Exec("UPDATE carts SET quantity = ? WHERE user_id = ? AND product_id = ?",
		cartItem.Quantity, userID, cartItem.ProductID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Шинэчлэхэд алдаа гарлаа: " + err.Error()})
		return
	}

	cart, err := GetCart(userID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсны шинэ мэдээллийг авч чадсангүй"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cart})
}

// 🛍️ Сагсны мэдээлэл авах (Handler)
func GetCartHandler(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Хэрэглэгчийн ID буруу байна"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	cart, err := GetCart(userID, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсны мэдээлэл авах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"cart": cart})
}

// 📦 Сагсны өгөгдлийг авах үндсэн функц
func GetCart(userID int, db *gorm.DB) ([]struct {
	ID          uint    `json:"id"`
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Price       float64 `json:"price"`
	Quantity    uint    `json:"quantity"`
	Image       string  `json:"image"`
}, error) {
	var cartItems []struct {
		ID          uint    `json:"id"`
		ProductID   uint    `json:"product_id"`
		ProductName string  `json:"product_name"`
		Price       float64 `json:"price"`
		Quantity    uint    `json:"quantity"`
		Image       string  `json:"image"`
	}

	query := `
		SELECT c.id, c.product_id, p.name AS product_name, p.price, c.quantity, p.image
		FROM carts c
		JOIN products p ON c.product_id = p.id
		WHERE c.user_id = ?`

	if err := db.Raw(query, userID).Scan(&cartItems).Error; err != nil {
		fmt.Println("❌ Query execution error:", err)
		return nil, err
	}

	return cartItems, nil
}
func ClearCartByUserID(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Хэрэглэгчийн ID буруу байна"})
		return
	}

	db := c.MustGet("db").(*gorm.DB) // context-оос db авна

	if err := db.Where("user_id = ?", userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагс хоослох үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Сагс амжилттай хоослогдлоо"})
}

func ClearCartByJWT(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрэх шаардлагатай"})
		return
	}

	var userID int
	switch v := userIDRaw.(type) {
	case float64:
		userID = int(v)
	case int:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "userID төрлийн алдаа"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	if err := db.Table("carts").Where("user_id = ?", userID).Delete(nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагс хоослох үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Сагс амжилттай хоослогдлоо"})
}

func GetOrderHistory(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрэх шаардлагатай"})
		return
	}

	var userID int
	switch v := userIDRaw.(type) {
	case float64:
		userID = int(v)
	case int:
		userID = v
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "userID type тохирохгүй байна"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)

	// 1. Захиалгуудыг авна
	var orders []struct {
		ID         uint    `json:"id"`
		Status     string  `json:"status"`
		CreatedAt  string  `json:"created_at"`
		TotalPrice float64 `json:"total_price"`
	}
	if err := db.Table("orders").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгуудыг авахад алдаа гарлаа"})
		return
	}

	// 2. Захиалгын ID жагсаалт
	orderIDs := make([]uint, 0, len(orders))
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}

	// 3. Захиалгын бараа авна
	type OrderItem struct {
		OrderID     uint    `json:"order_id"`
		ProductName string  `json:"product_name"`
		Price       float64 `json:"price"`
		Quantity    uint    `json:"quantity"`
	}
	var orderItems []OrderItem
	if len(orderIDs) > 0 {
		if err := db.Table("order_items AS oi").
			Select("oi.order_id, p.name AS product_name, p.price, oi.quantity").
			Joins("JOIN products p ON oi.product_id = p.id").
			Where("oi.order_id IN ?", orderIDs).
			Find(&orderItems).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгын бараа авахад алдаа гарлаа"})
			return
		}
	}

	// 4. Захиалга бүрт барааг холбох
	orderMap := make(map[uint][]OrderItem)
	for _, item := range orderItems {
		orderMap[item.OrderID] = append(orderMap[item.OrderID], item)
	}

	// 5. Эцсийн бүтэц
	type OrderWithItems struct {
		ID         uint        `json:"id"`
		Status     string      `json:"status"`
		CreatedAt  string      `json:"created_at"`
		TotalPrice float64     `json:"total_price"`
		Items      []OrderItem `json:"items"`
	}
	var result []OrderWithItems
	for _, order := range orders {
		result = append(result, OrderWithItems{
			ID:         order.ID,
			Status:     order.Status,
			CreatedAt:  order.CreatedAt,
			TotalPrice: order.TotalPrice,
			Items:      orderMap[order.ID],
		})
	}

	// 6. Буцаах
	c.JSON(http.StatusOK, gin.H{"orders": result})
}

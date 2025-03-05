package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 🛒 Сагсанд бүтээгдэхүүн нэмэх
func AddToCart(c *gin.Context) {
	var cartItem models.Cart

	// 📌 JSON хүсэлтийг зөв уншиж байгаа эсэхийг шалгах
	if err := c.ShouldBindJSON(&cartItem); err != nil {
		fmt.Println("❌ JSON Parse Error:", err) // 🔍 JSON формат асуудалтай байгааг шалгах
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	// 🔍 Хүсэлтээр ирсэн өгөгдлийг лог-д хэвлэх
	fmt.Println("🛠 Received Cart Item:", cartItem)

	// 📌 Хэрэглэгчийн ID орсон эсэхийг шалгах
	if cartItem.UserID == 0 {
		fmt.Println("❌ User ID is missing!") // 🔍 Хэрэглэгчийн ID алга байна уу?
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	// 📌 Бүтээгдэхүүнийг сагсанд нэмэх
	if err := config.DB.Create(&cartItem).Error; err != nil {
		fmt.Println("❌ Database Insert Error:", err) // 🔍 Өгөгдлийн сангийн алдаа байгаа эсэхийг шалгах
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add product to cart"})
		return
	}

	// ✅ JSON форматтай хариу буцаах
	fmt.Println("✅ Product added to cart:", cartItem)
	c.JSON(http.StatusOK, gin.H{"message": "Product added to cart"})
}

// 🛒 Хэрэглэгчийн сагсыг авах API
func GetCart(c *gin.Context) {
	userIDStr := c.Param("user_id")
	fmt.Println("🔍 Received request for userID:", userIDStr)

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		fmt.Println("❌ Invalid user ID:", userIDStr)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid User ID"})
		return
	}

	var cartItems []struct {
		ID          uint    `json:"id"`
		ProductID   uint    `json:"product_id"`
		ProductName string  `json:"product_name"`
		Price       float64 `json:"price"`
		Quantity    uint    `json:"quantity"`
	}

	query := `
        SELECT c.id, c.product_id, p.name AS product_name, p.price, c.quantity
        FROM carts c
        JOIN products p ON c.product_id = p.id
        WHERE c.user_id = ?
    `
	fmt.Println("🛠 Executing query:", query, "with userID:", userID)

	if err := config.DB.Raw(query, uint(userID)).Scan(&cartItems).Error; err != nil {
		fmt.Println("❌ Query execution error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Сагсны өгөгдөл авахад алдаа гарлаа"})
		return
	}

	fmt.Println("✅ Cart API Response:", cartItems)
	c.JSON(http.StatusOK, cartItems)
}

// ❌ Сагснаас бүтээгдэхүүн устгах
func RemoveFromCart(c *gin.Context) {
	cartIDStr := c.Param("id")

	// 📌 `cartID`-г `uint` болгон хөрвүүлэх
	cartID, err := strconv.ParseUint(cartIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Cart ID"})
		return
	}

	// 📌 Хэрэглэгчийн ID-г шалгах (нэмэлт аюулгүй байдал)
	var cartItem models.Cart
	if err := config.DB.First(&cartItem, uint(cartID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found in cart"})
		return
	}

	// 📌 Сагснаас устгах
	if err := config.DB.Delete(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove product from cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product removed from cart"})
}

package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 📌 Админ хяналтын самбарын өгөгдлийг авах
func GetAdminDashboard(c *gin.Context) {
	var products []models.Product
	var cartItems []models.Cart
	var orders []models.Order
	var users []models.User

	// 📌 Бүх бүтээгдэхүүн авах
	productCount := config.DB.Find(&products).RowsAffected

	// 📌 Бүх сагсны өгөгдөл авах
	cartCount := config.DB.Find(&cartItems).RowsAffected

	// 📌 Бүх захиалга авах
	orderCount := config.DB.Find(&orders).RowsAffected

	// 📌 Бүх хэрэглэгчийн мэдээлэл авах
	userCount := config.DB.Find(&users).RowsAffected

	// ✅ JSON форматтай өгөгдлийг буцаах
	c.JSON(http.StatusOK, gin.H{
		"total_products":  productCount,
		"total_cartItems": cartCount,
		"total_orders":    orderCount,
		"total_users":     userCount,
		"products":        products,
		"cart_items":      cartItems,
		"orders":          orders,
		"users":           users,
	})
}

// ❌ Бараа устгах API
func DeleteProduct(c *gin.Context) {
	productID := c.Param("id")

	if err := config.DB.Delete(&models.Product{}, productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Бүтээгдэхүүнийг устгах үед алдаа гарлаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Бүтээгдэхүүн амжилттай устгагдлаа!"})
}

// ❌ Захиалга устгах API
func DeleteOrder(c *gin.Context) {
	orderID := c.Param("id")

	if err := config.DB.Delete(&models.Order{}, orderID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалга устгах үед алдаа гарлаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Захиалга амжилттай устгагдлаа!"})
}

// ❌ Сагсны бүтээгдэхүүнийг устгах API
func DeleteCartItem(c *gin.Context) {
	cartID := c.Param("id")

	// 📌 ID байгаа эсэхийг шалгах
	if cartID == "" || cartID == "undefined" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Сагсны бүтээгдэхүүн устгах ID буруу байна!"})
		return
	}

	fmt.Println("🚀 PostgreSQL дээр сагсны бүтээгдэхүүн устгах хүсэлт ирлээ:", cartID)

	// 📌 PostgreSQL DELETE Query
	query := `DELETE FROM carts WHERE id = $1`
	result := config.DB.Exec(query, cartID)

	// 📌 Нөлөөлсөн мөрний тоо (устгагдсан эсэхийг шалгах)
	rowsAffected := result.RowsAffected
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Сагсны бүтээгдэхүүн олдсонгүй!"})
		return
	}

	fmt.Println("✅ Сагсны бүтээгдэхүүн амжилттай устлаа:", cartID)
	c.JSON(http.StatusOK, gin.H{"message": "Сагсны бүтээгдэхүүн амжилттай устгагдлаа!"})
}

package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"gorm.io/gorm"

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

func GetPurchaseOrderStats(c *gin.Context) {
	type Result struct {
		Total int `json:"total"`
	}

	var result Result
	query := `SELECT SUM(quantity) as total FROM inventory`
	if err := config.DB.Raw(query).Scan(&result).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Худалдан авалт авах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func GetSalesOrderStats(c *gin.Context) {
	type Result struct {
		Status string
		Count  int
	}

	var results []Result
	query := `
		SELECT status, COUNT(*) as count
		FROM orders
		GROUP BY status
	`
	if err := config.DB.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгын статистик авах үед алдаа гарлаа"})
		return
	}

	stats := map[string]int{
		"draft":     0,
		"confirmed": 0,
		"packed":    0,
		"shipped":   0,
	}

	for _, r := range results {
		switch r.Status {
		case "draft":
			stats["draft"] = r.Count
		case "confirmed":
			stats["confirmed"] = r.Count
		case "packed":
			stats["packed"] = r.Count
		case "shipped":
			stats["shipped"] = r.Count
		}
	}

	c.JSON(http.StatusOK, stats)
}

func GetOrders(c *gin.Context) {
	var orders []models.Order
	if err := config.DB.Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Захиалгыг татаж чадсангүй"})
		return
	}
	c.JSON(http.StatusOK, orders)
}
func CreateAdmin(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Мэдээлэл буруу байна"})
		return
	}

	// 🛠 Context-с DB авна
	db := c.MustGet("db").(*gorm.DB)

	// 🤖 Аль хэдийн бүртгэлтэй эсэхийг шалгах
	var existing models.User
	if err := db.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Энэ имэйл аль хэдийн бүртгэлтэй байна"})
		return
	}

	// 🔐 Argon2 хэш хийх
	hashedPassword, salt, err := hashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Нууц үг шифрлэхэд алдаа гарлаа!"})
		return
	}

	// ✅ Админ хэрэглэгч үүсгэх
	admin := models.User{
		Email:    req.Email,
		Password: hashedPassword,
		Salt:     salt,
		Role:     "admin",
		Verified: true,
	}

	if err := db.Create(&admin).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Хэрэглэгч үүсгэх үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "✅ Админ хэрэглэгч амжилттай үүсгэлээ",
		"user": gin.H{
			"id":     admin.ID,
			"email":  admin.Email,
			"role":   admin.Role,
			"status": "verified",
		},
	})
}

func DeleteAdmin(c *gin.Context) {
	id := c.Param("id")

	// Устгахын өмнө шалгах
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Админ олдсонгүй"})
		return
	}

	if user.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Энэ хэрэглэгч админ биш"})
		return
	}

	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Устгах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Админыг амжилттай устгалаа"})
}
func DemoteAdmin(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Хэрэглэгч олдсонгүй"})
		return
	}

	if user.Role != "admin" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Энэ хэрэглэгч аль хэдийн админ биш байна"})
		return
	}

	user.Role = "user"
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Эрх бууруулах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Админы эрхийг хаслаа"})
}
func GetAllAdmins(c *gin.Context) {
	var admins []models.User
	if err := config.DB.Where("role = ?", "admin").Find(&admins).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Админ жагсаалт татаж чадсангүй"})
		return
	}
	c.JSON(http.StatusOK, admins)
}

func AdminGetAllNotifications(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var notifs []models.Notification

	if err := db.Order("created_at DESC").Find(&notifs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Мэдэгдэл татахад алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, notifs)
}

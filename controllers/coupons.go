package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type CouponInput struct {
	Code               string  `json:"code"`
	DiscountPercentage float64 `json:"discount_percentage"`
	MaxUses            int     `json:"max_uses"`
	ExpiresAt          string  `json:"expires_at"`
}

// ✅ Купон жагсаалт авах
func GetCoupons(c *gin.Context) {
	var coupons []models.Coupon
	if err := config.DB.Order("created_at desc").Find(&coupons).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Купонуудыг татаж чадсангүй"})
		return
	}
	c.JSON(http.StatusOK, coupons)
}

// ✅ Купон үүсгэх
func CreateCoupon(c *gin.Context) {
	var input CouponInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	expiresAt, err := time.Parse("2006-01-02", input.ExpiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Огнооны формат буруу байна. YYYY-MM-DD"})
		return
	}

	if input.DiscountPercentage < 10 || input.DiscountPercentage > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Discount must be between 10 and 100"})
		return
	}

	if input.Code == "" {
		input.Code = generateRandomCode(8)
	}

	coupon := models.Coupon{
		Code:               input.Code,
		DiscountPercentage: input.DiscountPercentage,
		MaxUses:            input.MaxUses,
		ExpiresAt:          expiresAt,
		CreatedAt:          time.Now(),
	}

	if err := config.DB.Create(&coupon).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert coupon: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Купон амжилттай үүслээ", "code": input.Code})
}

// ✅ Купон устгах
func DeleteCoupon(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Coupon{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Купон устгахад алдаа гарлаа"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Купон амжилттай устлаа"})
}

// ✅ Купон код шалгах
func CheckCoupon(c *gin.Context) {
	code := c.Param("code")

	var coupon models.Coupon
	if err := config.DB.Where("code = ?", code).First(&coupon).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Купон олдсонгүй"})
		return
	}

	if time.Now().After(coupon.ExpiresAt) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Купоны хугацаа дууссан байна"})
		return
	}

	if coupon.DiscountPercentage < 10 || coupon.DiscountPercentage > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Discount хувь буруу байна"})
		return
	}

	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Нэвтрээгүй байна"})
		return
	}

	user := userVal.(models.User)
	exec := config.DB.Exec(
		"INSERT INTO coupon_usages (user_id, coupon_code, used_at) VALUES (?, ?, ?)",
		user.ID, code, time.Now(),
	)
	if exec.Error != nil {
		fmt.Println("⚠️ Купон ашиглалтын түүх бичихэд алдаа:", exec.Error)
	}

	c.JSON(http.StatusOK, gin.H{"discount": coupon.DiscountPercentage})
}

// ✅ Купон ашиглалт лог
func GetCouponUsageLogs(c *gin.Context) {
	type CouponLog struct {
		Name       string    `json:"name"`
		Email      string    `json:"email"`
		CouponCode string    `json:"coupon_code"`
		UsedAt     time.Time `json:"used_at"`
	}

	var logs []CouponLog
	err := config.DB.Raw(`
		SELECT users.name, users.email, coupon_usages.coupon_code, coupon_usages.used_at
		FROM coupon_usages
		JOIN users ON coupon_usages.user_id = users.id
		ORDER BY coupon_usages.used_at DESC
	`).Scan(&logs).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Купоны лог татахад алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, logs)
}

// ✅ Random купон үүсгэгч
func generateRandomCode(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := make([]byte, n)
	for i := range code {
		code[i] = letters[r.Intn(len(letters))]
	}
	return string(code)
}

package controllers

import (
	"database/sql"
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq" // PostgreSQL driver
)

var db *sql.DB

// init функц нь өгөгдлийн сантай холбогдоно.
func init() {
	var err error
	db, err = sql.Open("postgres", "postgres://postgres:1234@localhost:5432/liquor_store?sslmode=disable")

	if err != nil {
		panic("Failed to connect to the database: " + err.Error())
	}
}

// GetSponsors нь бүх sponsor-уудыг авах функц.
func GetSponsors(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, logo_url FROM sponsors")
	if err != nil {
		c.JSON(500, gin.H{"error": "DB-с sponsor мэдээлэл авах үед алдаа гарлаа: " + err.Error()})
		return
	}
	defer rows.Close()

	var sponsors []models.Sponsor
	baseURL := "http://localhost:8080" // Энд хатуу тогтоож туршиж болно

	for rows.Next() {
		var sponsor models.Sponsor
		if err := rows.Scan(&sponsor.ID, &sponsor.Name, &sponsor.LogoURL); err != nil {
			c.JSON(500, gin.H{"error": "Row унших үед алдаа: " + err.Error()})
			return
		}

		// Image URL-г бүрэн болгож өгнө
		sponsor.Image = fmt.Sprintf("%s/api/uploads/%s", baseURL, sponsor.LogoURL)
		sponsors = append(sponsors, sponsor)
	}

	if len(sponsors) == 0 {
		c.JSON(404, gin.H{"error": "Идэвхтэй sponsor байхгүй байна"})
		return
	}

	c.JSON(200, sponsors)
}

// AddSponsor нь шинэ sponsor нэмэх функц.
func AddSponsor(c *gin.Context) {
	var sponsor models.Sponsor
	if err := c.ShouldBindJSON(&sponsor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Шинэ sponsor-ыг өгөгдлийн санд нэмэх
	_, err := db.Exec("INSERT INTO sponsors (name, logo_url) VALUES ($1, $2)", sponsor.Name, sponsor.LogoURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error adding sponsor to the database: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sponsor)
}

// DeleteSponsor нь sponsor устгах функц.
func DeleteSponsor(c *gin.Context) {
	id := c.Param("id") // URL-аас sponsor-ийн ID-г авах

	// Sponsor-ыг өгөгдлийн санд устгах
	_, err := db.Exec("DELETE FROM sponsors WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting sponsor from the database: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Sponsor deleted successfully"})
}

func GetUserSetting(c *gin.Context) {
	userId := c.Param("userId")

	var setting models.UserSetting
	if err := config.DB.Where("user_id = ?", userId).First(&setting).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User setting not found"})
		return
	}

	c.JSON(http.StatusOK, setting)
}

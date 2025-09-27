package db

import (
	"fmt"
	"liquor-store/models"
	"log"
	"math/rand"

	"gorm.io/gorm"
)

// SeedProducts - Бүтээгдэхүүнүүдийг автоматаар үүсгэж өгөгдлийн санд хадгалах
func SeedProducts(db *gorm.DB) {
	productData := []struct {
		Name        string
		Description string
		Image       string
		Category    string
	}{
		{"Santero Black", "Италийн оргилуун дарс", "uploads/Santero Black.jpg", "Sparkling Wine"},
		{"Maxale Appassimento", "Баялаг амттай улаан дарс", "uploads/Maxale Appassimento.jpg", "Red Wine"},
		{"Maxale Chardonnay", "Чанартай цагаан дарс", "uploads/Maxale Chardonnay.jpg", "White Wine"},
		{"Kaho Wine", "Японы дарс", "uploads/Kaho Wine.png", "Exclusive Wine"},
		{"Santero 9.5.8 Classic", "Классик оргилуун дарс", "uploads/Santero 9.5.8 Classic.jpg", "Sparkling Wine"},
		{"Santero 9.5.8 Mango", "Манго амттай оргилуун дарс", "uploads/Santero 9.5.8 Mango.jpg", "Flavored Wine"},
		{"Santero 9.5.8 Blue", "Онцгой цэнхэр оргилуун дарс", "uploads/Santero 9.5.8 Blue.jpg", "Flavored Wine"},
		{"Hennessy XO", "Дээд зэрэглэлийн коньяк", "uploads/Hennessy XO.jpg", "Cognac"},
		{"Santero 9.5.8 Gold", "Алтан өнгөтэй оргилуун дарс", "uploads/Santero 9.5.8 Gold.jpg", "Exclusive Wine"},
	}

	// Категориудыг өгөгдлийн сангаас татах
	var categories []models.Category
	db.Find(&categories)

	// Категорийн нэр ба ID-г харьцуулж хадгалах map
	categoryMap := make(map[string]uint)
	for _, cat := range categories {
		categoryMap[cat.Name] = cat.ID
	}

	// 150 бүтээгдэхүүн нэмэх
	for i := 1; i <= 150; i++ {
		randomIndex := rand.Intn(len(productData))
		productInfo := productData[randomIndex]

		// Категорийн ID-г categoryMap-аас авах
		categoryID, exists := categoryMap[productInfo.Category]
		if !exists {
			log.Fatalf("❌ Алдаа: '%s' нэртэй категори олдсонгүй", productInfo.Category)
		}

		product := models.Product{
			Name:        productInfo.Name,
			Price:       float64(rand.Intn(50000-23000) + 23000),
			Description: productInfo.Description,
			Image:       productInfo.Image,
			CategoryID:  categoryID,
		}

		result := db.Create(&product)
		if result.Error != nil {
			log.Fatalf("❌ Өгөгдөл оруулахад алдаа гарлаа: %v", result.Error)
		}
	}

	fmt.Println("✅ 150 бүтээгдэхүүн төрлөөр амжилттай нэмэгдлээ! 🚀")
}

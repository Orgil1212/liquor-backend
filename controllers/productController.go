package controllers

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// getImageUrl generates the full URL for a given image filename
func getImageUrl(filename string) string {
	baseURL := "http://localhost:8080"
	if filename != "" {
		// ✅ Uploads доторх файлуудыг зөв замаар өгөх
		return baseURL + "/api/uploads/" + filename
	}
	return baseURL + "/api/uploads/default.jpg"
}

// Бүтээгдэхүүн авах API
func GetProducts(c *gin.Context) {
	type ProductWithCategory struct {
		ID          uint    `json:"id"`
		Name        string  `json:"name"`
		Price       float64 `json:"price"`
		Description string  `json:"description"`
		Image       string  `json:"image"`
		CategoryID  uint    `json:"category_id"`
		Category    string  `json:"category"` // 👉 category.description-г энд хадгална
	}

	var products []ProductWithCategory

	query := `
		SELECT 
			products.id, 
			products.name, 
			products.price, 
			products.description, 
			products.image, 
			products.category_id, 
			categories.description AS category
		FROM products
		LEFT JOIN categories ON products.category_id = categories.id
	`

	if err := config.DB.Raw(query).Scan(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products with categories: " + err.Error()})
		return
	}

	// 🔗 Зураг бүрэн URL болгох
	for i := range products {
		products[i].Image = getImageUrl(products[i].Image)
	}

	c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
	var product models.Product

	// Форм дата (multipart form) задлах
	err := c.Request.ParseMultipartForm(32 << 20) // 32MB хүртэл
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form data"})
		return
	}

	name := c.Request.FormValue("name")
	priceStr := c.Request.FormValue("price")
	description := c.Request.FormValue("description")
	categoryIDStr := c.Request.FormValue("category_id")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid price format"})
		return
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image file is required"})
		return
	}

	// Зургийн файлын замыг хадгалах
	filePath := "./uploads/" + file.Filename
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
		return
	}

	// Бүтээгдэхүүнийг үүсгэж хадгалах
	product = models.Product{
		Name:        name,
		Price:       price,
		Description: description,
		Image:       file.Filename, // Хадгалсан зургийн файлын нэр
		CategoryID:  uint(categoryID),
	}

	if err := config.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added successfully", "product": product})
}

// Бүтээгдэхүүнүүдийн тоог авах API
func GetProductsCount(c *gin.Context) {
	var products []models.Product
	result := config.DB.Find(&products)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(products)})
}

// Хэрэглэгчийн сагсанд байгаа бүтээгдэхүүний тоог авах
func GetCartCount(c *gin.Context) {
	userID := c.Param("user_id")
	var cartItems []models.Cart
	if err := config.DB.Where("user_id = ?", userID).Find(&cartItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(cartItems)})
}

func GetFeaturedProducts(c *gin.Context) {
	var products []models.Product
	if err := config.DB.Where("is_featured = ?", true).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Онцлох бүтээгдэхүүн татахад алдаа гарлаа!"})
		return
	}
	c.JSON(http.StatusOK, products)
}

// Захиалгуудын тоог авах
func GetOrdersCount(c *gin.Context) {
	var orders []models.Order
	if err := config.DB.Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(orders)})
}
func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category added successfully", "category": category})
}

func GetProductsByCategory(c *gin.Context) {
	categoryID := c.Param("id")
	var products []models.Product

	if err := config.DB.Where("category_id = ?", categoryID).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

// GetCategories - Бүх ангилалуудыг авах API
func GetCategories(c *gin.Context) {
	var categories []models.Category

	// 📌 Өгөгдлийн сангаас бүх категориудыг авах
	result := config.DB.Find(&categories)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	// 📌 Хэрэв категориуд олдоогүй бол 404 буцаах
	if len(categories) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No categories found"})
		return
	}

	// ✅ JSON форматтай хариу буцаах
	c.JSON(http.StatusOK, categories)
}

// backend/controllers/product.go
func GetProductImage(c *gin.Context) {
	id := c.Param("id")
	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Бүтээгдэхүүн олдсонгүй"})
		return
	}
	if product.Image == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Зураг бүртгэгдээгүй байна"})
		return
	}

	c.File("./uploads/" + product.Image) // ← Энэ мөр бол зөв
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		CategoryID  uint    `json:"category_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Оролтын формат буруу байна!"})
		return
	}

	var product models.Product
	if err := DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Бүтээгдэхүүн олдсонгүй!"})
		return
	}

	product.Name = input.Name
	product.Description = input.Description
	product.Price = input.Price
	product.CategoryID = input.CategoryID

	if err := DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Шинэчлэх үед алдаа гарлаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Амжилттай шинэчлэгдлээ!", "product": product})
}
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	if err := config.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func UpdateProductImage(c *gin.Context) {
	id := c.Param("id")

	// Зураг авах
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Зураг олдсонгүй!"})
		return
	}

	// Файлын нэр хадгалах
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
	savePath := "./uploads/" + filename

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Зураг хадгалах үед алдаа!"})
		return
	}

	// Бүтээгдэхүүн шинэчлэх
	var product models.Product
	if err := DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Бүтээгдэхүүн олдсонгүй!"})
		return
	}

	product.Image = filename
	if err := DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Зураг шинэчлэх үед алдаа!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Зураг амжилттай шинэчлэгдлээ", "image": filename})
}

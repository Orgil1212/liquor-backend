package controllers

import (
	"encoding/csv"
	"log"
	"net/http"
	"strconv"
	"time"

	"liquor-store/config"
	"liquor-store/models"

	"github.com/gin-gonic/gin"
)

func GetSoldProductsChart(c *gin.Context) {
	type Result struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	}

	var results []Result
	query := `
		SELECT product_id, SUM(quantity) AS quantity
		FROM order_items
		GROUP BY product_id
		ORDER BY quantity DESC
	`
	if err := config.DB.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Худалдаалагдсан бүтээгдэхүүн татах үед алдаа гарлаа"})
		return
	}

	c.JSON(http.StatusOK, results)
}

func GetInventory(c *gin.Context) {
	var inventory []models.Inventory
	if err := config.DB.Find(&inventory).Error; err != nil {
		log.Println("❌ Inventory fetch error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Өгөгдөл ачаалах үед алдаа гарлаа"})
		return
	}
	c.JSON(http.StatusOK, inventory)
}

func ToggleInventoryStatus(c *gin.Context) {
	id := c.Param("id")
	var item models.Inventory
	if err := config.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item олдсонгүй"})
		return
	}
	if item.Status == "pending" {
		item.Status = "delivered"
	} else {
		item.Status = "pending"
	}
	if err := config.DB.Save(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Статус шинэчлэх үед алдаа гарлаа"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func ExportInventoryCSV(c *gin.Context) {
	var inventory []models.Inventory
	if err := config.DB.Find(&inventory).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Inventory татах үед алдаа гарлаа"})
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=inventory.csv")
	w := csv.NewWriter(c.Writer)
	defer w.Flush()

	w.Write([]string{"ID", "ProductID", "SupplierID", "Quantity", "RestockDate", "ExpirationDate", "Status", "CreatedAt"})

	for _, item := range inventory {
		restock := ""
		if !item.RestockDate.IsZero() {
			restock = item.RestockDate.Format("2006-01-02")
		}
		expire := ""
		if !item.ExpirationDate.IsZero() {
			expire = item.ExpirationDate.Format("2006-01-02")
		}
		record := []string{
			strconv.Itoa(int(item.ID)),
			strconv.Itoa(int(item.ProductID)),
			strconv.Itoa(int(item.SupplierID)),
			strconv.Itoa(item.Quantity),
			restock,
			expire,
			item.Status,
			item.CreatedAt.Format("2006-01-02 15:04"),
		}
		w.Write(record)
	}
}

func DeleteInventoryItem(c *gin.Context) {
	id := c.Param("id")
	var item models.Inventory
	if err := config.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory item олдсонгүй"})
		return
	}
	if err := config.DB.Delete(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Устгах үед алдаа гарлаа"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Амжилттай устгагдлаа"})
}

func CreateInventoryItem(c *gin.Context) {
	var input struct {
		ProductID      uint   `json:"product_id"`
		SupplierID     uint   `json:"supplier_id"`
		Quantity       int    `json:"quantity"`
		RestockDateStr string `json:"restock_date"`
		ExpireDateStr  string `json:"expiration_date"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Мэдээлэл буруу байна: " + err.Error()})
		return
	}

	if input.RestockDateStr == "" || input.ExpireDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Огнооны талбарууд хоосон байна"})
		return
	}

	restockDate, err := time.Parse("2006-01-02", input.RestockDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "restock_date буруу байна: " + err.Error()})
		return
	}

	expireDate, err := time.Parse("2006-01-02", input.ExpireDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "expiration_date буруу байна: " + err.Error()})
		return
	}

	newItem := models.Inventory{
		ProductID:      input.ProductID,
		SupplierID:     input.SupplierID,
		Quantity:       input.Quantity,
		RestockDate:    restockDate,
		ExpirationDate: expireDate,
		Status:         "pending",
	}

	if err := config.DB.Create(&newItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Нөөц нэмэх үед алдаа гарлаа: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Нөөц амжилттай нэмэгдлээ",
		"data":    newItem,
	})
}

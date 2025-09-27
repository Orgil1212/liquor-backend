package controllers

import (
	"liquor-store/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReportResponse struct {
	TotalOrders  int                     `json:"totalOrders"`
	TotalRevenue float64                 `json:"totalRevenue"`
	AverageOrder float64                 `json:"averageOrder"`
	TopProducts  []TopSellingProductInfo `json:"topProducts"`
}

type TopSellingProductInfo struct {
	ProductID uint   `json:"product_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
}

func GetReport(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	// 🗓️ Query параметрүүд
	start := c.Query("start") // Жишээ: 2025-04-01
	end := c.Query("end")     // Жишээ: 2025-04-14

	// 🧾 Orders Table дээр огноогоор шүүх
	orderQuery := db.Model(&models.Order{})
	if start != "" && end != "" {
		orderQuery = orderQuery.Where("created_at BETWEEN ? AND ?", start, end)
	} else if start != "" {
		orderQuery = orderQuery.Where("created_at >= ?", start)
	} else if end != "" {
		orderQuery = orderQuery.Where("created_at <= ?", end)
	}

	var totalOrders int64
	orderQuery.Count(&totalOrders)

	var totalRevenue float64
	orderQuery.Select("SUM(total_price)").Scan(&totalRevenue)

	averageOrder := 0.0
	if totalOrders > 0 {
		averageOrder = totalRevenue / float64(totalOrders)
	}

	// 📦 Top Products (огноогоор order_items-ийг шүүх)
	topProducts := []TopSellingProductInfo{}
	productQuery := `
		SELECT p.id AS product_id, p.name, SUM(oi.quantity) AS quantity
		FROM order_items oi
		JOIN products p ON oi.product_id = p.id
		JOIN orders o ON oi.order_id = o.id
		WHERE 1=1
	`
	args := []interface{}{}

	if start != "" && end != "" {
		productQuery += " AND o.created_at BETWEEN ? AND ?"
		args = append(args, start, end)
	} else if start != "" {
		productQuery += " AND o.created_at >= ?"
		args = append(args, start)
	} else if end != "" {
		productQuery += " AND o.created_at <= ?"
		args = append(args, end)
	}

	productQuery += " GROUP BY p.id, p.name ORDER BY quantity DESC LIMIT 5"

	db.Raw(productQuery, args...).Scan(&topProducts)

	c.JSON(http.StatusOK, ReportResponse{
		TotalOrders:  int(totalOrders),
		TotalRevenue: totalRevenue,
		AverageOrder: averageOrder,
		TopProducts:  topProducts,
	})
}

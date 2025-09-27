zpackage routes

import (
	"liquor-store/config"
	"liquor-store/controllers"
	"time"

	"liquor-store/models"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.New()

	// ✅ Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(func(c *gin.Context) {
		c.Set("db", config.DB)
		c.Next()
	})

	api := r.Group("/api")

	// --------------------
	// 🔓 Public routes
	// --------------------
	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)
	api.GET("/profile/:id", controllers.GetProfile)
	api.POST("/check-user", controllers.CheckUserExists)
	api.POST("/forgot-password", controllers.ForgotPassword)
	api.POST("/request-magic-link", controllers.RequestMagicLink)
	api.GET("/magic-login", controllers.MagicLogin)
	api.POST("/verify-code", controllers.VerifyCode)

	api.GET("/products", controllers.GetProducts)
	api.GET("/products/:id/image", controllers.GetProductImage)
	api.GET("/products/featured", controllers.GetFeaturedProducts)
	api.GET("/products/category/:id", controllers.GetProductsByCategory)
	api.GET("/products/count", controllers.GetProductsCount)
	api.GET("/api/orders/:id", controllers.GetOrderById)

	api.GET("/categories", controllers.GetCategories)
	api.GET("/categories/:id", controllers.GetCategoryById)

	api.GET("/sponsors", controllers.GetSponsors)
	api.POST("/sponsors/:id", controllers.AddSponsor)
	api.DELETE("/sponsors/:id", controllers.DeleteSponsor)

	api.GET("/suppliers", controllers.GetSuppliers)
	api.GET("/notifications/:id", controllers.GetNotifications)
	api.POST("/notifications", controllers.CreateNotification)
	api.PUT("/notifications/:id/read", controllers.MarkNotificationRead)
	api.PUT("/notifications/read-all", controllers.MarkAllRead)
	api.DELETE("/notifications/:id", controllers.DeleteNotification)

	api.GET("/settings/:userId", controllers.GetUserSetting)

	api.GET("/orders/:id", controllers.GetOrderForFrontend)

	api.GET("/notifications", func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(400, gin.H{"error": "user_id is required"})
			return
		}

		var notifications []models.Notification
		config.DB.Where("user_id = ?", userID).Find(&notifications)

		c.JSON(200, notifications)
	})

	// ------------------------
	// 🔐 User Authenticated
	// ------------------------
	user := api.Group("/")
	user.Use(JWTMiddleware())
	{
		user.GET("/auth-check", controllers.AuthRequired)
		user.POST("/cart", controllers.AddToCart)
		user.DELETE("/cart/:id", controllers.RemoveFromCart)
		user.GET("/cart/:user_id", controllers.GetCartHandler)
		user.GET("/cart/:user_id/count", controllers.GetCartCount)
		user.POST("/order", controllers.CreateOrder)
		user.PUT("/update-profile", controllers.UpdateProfile)
		user.GET("/coupons/:code", controllers.CheckCoupon)
		user.POST("/deliveries", controllers.CreateDelivery)
		user.DELETE("/delete-all", controllers.DeleteAllNotifications)
		user.DELETE("/cart/clear", controllers.ClearCartByJWT)
		user.GET("/orders/history", controllers.GetOrderHistory)
		// user.GET("/admin/orders", controllers.GetAllOrders)
		// user.DELETE("/cart/:user_id", controllers.ClearCartByUserID)

	}

	// ------------------------
	// 🛡 Admin Only Routes
	// ------------------------
	admin := api.Group("/admin")
	admin.Use(JWTMiddleware(), AdminMiddleware())
	{
		// Dashboard & Users
		admin.GET("/dashboard", controllers.GetAdminDashboard)

		// Product & Inventory
		admin.POST("/products", controllers.CreateProduct)
		admin.PUT("/products/:id", controllers.UpdateProduct)
		admin.PUT("/products/:id/image", controllers.UpdateProductImage)
		admin.DELETE("/products/:id", controllers.DeleteProduct)

		admin.POST("/inventory", controllers.CreateInventoryItem)
		admin.GET("/inventory", controllers.GetInventory)
		admin.PATCH("/inventory/:id/status", controllers.ToggleInventoryStatus)
		admin.GET("/inventory/export/csv", controllers.ExportInventoryCSV)
		admin.DELETE("/inventory/:id", controllers.DeleteInventoryItem)

		// Orders & Reports
		admin.GET("/orders", controllers.GetOrders)
		admin.PATCH("/orders/:id", controllers.UpdateOrderStatus)
		admin.GET("/orders/:id/invoice", controllers.GetOrderInvoice)
		admin.DELETE("/orders/:id", controllers.DeleteOrder)
		admin.GET("/report", controllers.GetReport)
		admin.GET("/orders/:id", controllers.GetOrderById)
		admin.PATCH("/orders/:id/status", controllers.UpdateOrderStatus)
		admin.GET("/api/admin/orders/:id", controllers.GetOrderDetails)

		// Charts
		admin.GET("/chart/sold", controllers.GetSoldProductsChart)
		admin.GET("/chart/sales", controllers.GetSalesOrderStats)
		admin.GET("/chart/purchase", controllers.GetPurchaseOrderStats)

		// Delivery
		admin.GET("/deliveries", controllers.GetDeliveries)
		admin.GET("/deliveries/:id", controllers.GetDeliveryById)
		admin.PUT("/deliveries/:id", controllers.UpdateDelivery)
		admin.PATCH("/deliveries/:id/status", controllers.UpdateDeliveryStatus)
		admin.DELETE("/deliveries/:id", controllers.DeleteDelivery)

		// Coupons
		admin.GET("/coupons", controllers.GetCoupons)
		admin.POST("/coupons", controllers.CreateCoupon)
		admin.DELETE("/coupons/:id", controllers.DeleteCoupon)
		admin.GET("/coupons/usage", controllers.GetCouponUsageLogs)

		// Admin users
		admin.POST("/create", controllers.CreateAdmin)
		admin.GET("/admins", controllers.GetAllAdmins)
		admin.PUT("/admins/:id/demote", controllers.DemoteAdmin)
		admin.DELETE("/admins/:id", controllers.DeleteAdmin)

		// Admin logs
		admin.GET("/logs/login", controllers.GetLoginLogs)
		admin.GET("/logs/actions", controllers.GetAdminActionLogs)

		// Users
		admin.GET("/users", controllers.GetAllUsers)
		admin.PUT("/users/:id/role", controllers.UpdateUserRole)
		admin.DELETE("/users/:id", controllers.DeleteUser)

		// Site settings
		admin.GET("/settings", controllers.GetSiteSettings)
		admin.PUT("/settings", controllers.UpdateSiteSettings)

		//notify
		admin.GET("/notifications", controllers.AdminGetAllNotifications)
	}

	return r
}

// ✅ JWT Middleware
func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(401, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("your-secret-key"), nil
		})
		if err != nil || !token.Valid {
			c.JSON(401, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(401, gin.H{"error": "Invalid token payload"})
			c.Abort()
			return
		}

		var userID float64
		var found bool
		for _, key := range []string{"user_id", "id", "sub"} {
			if uid, ok := claims[key].(float64); ok {
				userID = uid
				found = true
				break
			}
		}
		if !found {
			c.JSON(401, gin.H{"error": "user_id not found in token"})
			c.Abort()
			return
		}

		// 🔥 Нэмэлт: хэрэглэгчийг DB-с авах
		var user models.User
		if err := config.DB.First(&user, uint(userID)).Error; err != nil {
			c.JSON(401, gin.H{"error": "Хэрэглэгч олдсонгүй"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("userID", userID)
		c.Set("userRole", user.Role)
		c.Set("userToken", token)
		c.Set("user_id", claims["user_id"])

		c.Next()
	}
}

// ✅ Admin Middleware
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(403, gin.H{"error": "Admin authorization token required"})
			c.Abort()
			return
		}

		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("your-secret-key"), nil
		})
		if err != nil || !token.Valid {
			c.JSON(403, gin.H{"error": "Invalid admin token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(403, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			c.JSON(403, gin.H{"error": "Admin privileges required"})
			c.Abort()
			return
		}

		c.Set("userToken", token)
		c.Next()
	}
}

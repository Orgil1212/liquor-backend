package main

import (
	"fmt"
	"liquor-store/config"
	"liquor-store/routes"

	"github.com/joho/godotenv"
)

func main() {
	// ⏳ .env ачааллах
	godotenv.Load()

	// 📦 DB холболt
	config.ConnectDatabase()

	// ✅ Бүх route болон middleware-тай Gin engine-ээ авна
	r := routes.SetupRouter()

	// 🖼 Зурагны зам (uploads)
	r.Static("/api/uploads", "./uploads")

	// 🚀 Сервер асаах
	fmt.Println("🚀 Сервер 8080 порт дээр ажиллаж байна...")
	r.Run(":8080")
}

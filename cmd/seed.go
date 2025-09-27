package main

import (
	"liquor-store/config"
	"liquor-store/db"
)

func main() {
	// Өгөгдлийн сантай холбогдох
	config.ConnectDatabase()

	// Бүтээгдэхүүнүүдийг seed хийх
	db.SeedProducts(config.DB)
}

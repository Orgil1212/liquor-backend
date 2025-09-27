package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	// Adjust the path to your models package
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	dsn := "host=localhost user=postgres password=1234 dbname=liquor_store port=5432 sslmode=disable"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	// // // // AutoMigrate ашиглан хүснэгтүүдийг автоматаар үүсгэх
	// err = database.AutoMigrate(&models.Cart{})
	// if err != nil {
	// 	log.Fatal("Хүснэгт үүсгэхэд алдаа гарлаа:", err)
	// }

	if err != nil {
		log.Fatal("❌ Өгөгдлийн сантай холбогдож чадсангүй:", err)
	}

	DB = database
	return DB
}

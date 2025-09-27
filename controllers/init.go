package controllers

import "gorm.io/gorm"

// ✅ Глобал хувьсагч DB
var DB *gorm.DB

// ✅ Main.go-аас дуудах функц
func InitDB(db *gorm.DB) {
	DB = db
}

package database

import (
	"log"

	"auth-system/config"
	"auth-system/models"
	"auth-system/utils"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// DB holds the database connection
var DB *gorm.DB

// ConnectDB initializes the database connection and runs migrations
func ConnectDB() {
	dbName := config.GetEnv("DB_NAME", "auth.db")
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connected successfully")

	// Auto-create database tables
	err = db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed")

	DB = db

	createDefaultAdmin()
}

// createDefaultAdmin creates an admin user if one doesn't exist
func createDefaultAdmin() {
	var count int64
	DB.Model(&models.User{}).Where("role = ?", "admin").Count(&count)
	if count == 0 {
		hashedPassword, _ := utils.HashPassword("admin123")
		admin := models.User{
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: hashedPassword,
			Role:     "admin",
		}
		DB.Create(&admin)
		log.Println("Default admin user created (admin@example.com / admin123)")
	}
}

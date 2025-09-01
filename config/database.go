package config

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() *gorm.DB {
	// MySQL connection parameters
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "12345678")
	dbName := getEnv("DB_NAME", "student_management")

	// Create DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")
	return DB
}

func LoadEnv() {
	// Load environment variables from .env file if it exists
	// For now, we'll use default values
	// In production, you'd load from .env file
	log.Println("Environment loaded")
	log.Println("Database configuration:")
	log.Printf("  Host: %s", getEnv("DB_HOST", "localhost"))
	log.Printf("  Port: %s", getEnv("DB_PORT", "3306"))
	log.Printf("  User: %s", getEnv("DB_USER", "root"))
	log.Printf("  Database: %s", getEnv("DB_NAME", "student_management"))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

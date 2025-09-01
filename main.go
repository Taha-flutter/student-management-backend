package main

import (
	"log"
	"student-management/config"
	"student-management/routes"
	"student-management/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Initialize database
	db := config.InitDB()
	
	// Auto migrate database tables
	db.AutoMigrate(
		&models.User{},
		&models.Course{},
		&models.Enrollment{},
		&models.Grade{},
		&models.Attendance{},
	)

	// Create default courses if they don't exist
	createDefaultCourses(db)

	// Initialize Gin router
	r := gin.Default()

	// Setup CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Setup routes
	routes.SetupRoutes(r, db)

	// Start server
	log.Println("Server starting on port 8080...")
	r.Run(":8080")
}

func createDefaultCourses(db *gorm.DB) {
	courses := []models.Course{
		{Name: "Mathematics", Code: "MATH101"},
		{Name: "Science", Code: "SCI101"},
		{Name: "English", Code: "ENG101"},
	}

	for _, course := range courses {
		var existingCourse models.Course
		if db.Where("code = ?", course.Code).First(&existingCourse).RowsAffected == 0 {
			db.Create(&course)
		}
	}
}

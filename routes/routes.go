package routes

import (
	"student-management/handlers"
	"student-management/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	// Add database to context
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// Public routes
	public := r.Group("/api")
	{
		public.POST("/login", handlers.Login)
		public.POST("/signup", handlers.Signup)
	}

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// Student routes
		student := protected.Group("/student")
		student.Use(middleware.RequireRole("student"))
		{
			student.GET("/grades/:student_id", handlers.GetStudentGrades)
			student.GET("/attendance/:student_id", handlers.GetStudentAttendance)
		}

		// Teacher routes
		teacher := protected.Group("/teacher")
		teacher.Use(middleware.RequireRole("teacher"))
		{
			// Grade management
			teacher.POST("/grades", handlers.AddGrade)
			teacher.GET("/grades/course/:course_id", handlers.GetCourseGrades)
			teacher.GET("/grades/student/:student_id", handlers.GetStudentGrades)

			// Attendance management
			teacher.POST("/attendance", handlers.MarkAttendance)
			teacher.POST("/attendance/bulk", handlers.BulkMarkAttendance)
			teacher.GET("/attendance/course/:course_id", handlers.GetCourseAttendance)
			teacher.GET("/attendance/student/:student_id", handlers.GetStudentAttendance)
		}

		// Common routes for both roles
		common := protected.Group("/")
		{
			common.GET("/profile", func(c *gin.Context) {
				userID := c.MustGet("user_id").(uint)
				role := c.MustGet("role").(string)
				email := c.MustGet("email").(string)

				c.JSON(200, gin.H{
					"user_id": userID,
					"role":    role,
					"email":   email,
				})
			})
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "Student Management System is running"})
	})
}

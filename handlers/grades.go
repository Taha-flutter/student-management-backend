package handlers

import (
	"net/http"
	"strconv"
	"student-management/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GradeRequest struct {
	StudentID uint    `json:"student_id" binding:"required"`
	CourseID  uint    `json:"course_id" binding:"required"`
	Score     float64 `json:"score" binding:"required"`
	MaxScore  float64 `json:"max_score" binding:"required"`
	Type      string  `json:"type" binding:"required"`
	Comments  string  `json:"comments"`
}

func AddGrade(c *gin.Context) {
	var req GradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	teacherID := c.MustGet("user_id").(uint)

	// Verify teacher is assigned to the course
	var course models.Course
	if err := db.Where("id = ? AND teacher_id = ?", req.CourseID, teacherID).First(&course).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not assigned to this course"})
		return
	}

	// Check if grade already exists for this student, course, and type
	var existingGrade models.Grade
	if err := db.Where("student_id = ? AND course_id = ? AND type = ?", req.StudentID, req.CourseID, req.Type).First(&existingGrade).Error; err == nil {
		// Update existing grade
		existingGrade.Score = req.Score
		existingGrade.MaxScore = req.MaxScore
		existingGrade.Comments = req.Comments
		existingGrade.GradedAt = time.Now()

		if err := db.Save(&existingGrade).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update grade"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Grade updated successfully", "grade": existingGrade})
		return
	}

	// Create new grade
	grade := models.Grade{
		StudentID: req.StudentID,
		CourseID:  req.CourseID,
		Score:     req.Score,
		MaxScore:  req.MaxScore,
		Type:      req.Type,
		Comments:  req.Comments,
		GradedBy:  teacherID,
		GradedAt:  time.Now(),
	}

	if err := db.Create(&grade).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create grade"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Grade added successfully", "grade": grade})
}

func GetStudentGrades(c *gin.Context) {
	studentIDStr := c.Param("student_id")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	userID := c.MustGet("user_id").(uint)
	userRole := c.MustGet("role").(string)

	// Students can only view their own grades, teachers can view any student's grades
	if userRole == "student" && userID != uint(studentID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own grades"})
		return
	}

	var grades []models.Grade
	if err := db.Where("student_id = ?", studentID).Preload("Course").Find(&grades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch grades"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"grades": grades})
}

func GetCourseGrades(c *gin.Context) {
	courseIDStr := c.Param("course_id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	teacherID := c.MustGet("user_id").(uint)
	userRole := c.MustGet("role").(string)

	// Only teachers can view course grades
	if userRole != "teacher" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only teachers can view course grades"})
		return
	}

	// Verify teacher is assigned to the course
	var course models.Course
	if err := db.Where("id = ? AND teacher_id = ?", courseID, teacherID).First(&course).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not assigned to this course"})
		return
	}

	var grades []models.Grade
	if err := db.Where("course_id = ?", courseID).Preload("Student").Preload("Course").Find(&grades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch grades"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"grades": grades})
}

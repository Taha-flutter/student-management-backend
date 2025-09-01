package handlers

import (
	"net/http"
	"strconv"
	"student-management/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AttendanceRequest struct {
	StudentID uint   `json:"student_id" binding:"required"`
	CourseID  uint   `json:"course_id" binding:"required"`
	Date      string `json:"date" binding:"required"`
	Status    string `json:"status" binding:"required,oneof=present absent late"`
}

func MarkAttendance(c *gin.Context) {
	var req AttendanceRequest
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

	// Parse date
	attendanceDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Check if attendance already exists for this student, course, and date
	var existingAttendance models.Attendance
	if err := db.Where("student_id = ? AND course_id = ? AND date = ?", req.StudentID, req.CourseID, attendanceDate).First(&existingAttendance).Error; err == nil {
		// Update existing attendance
		existingAttendance.Status = req.Status
		existingAttendance.UpdatedAt = time.Now()

		if err := db.Save(&existingAttendance).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attendance"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Attendance updated successfully", "attendance": existingAttendance})
		return
	}

	// Create new attendance record
	attendance := models.Attendance{
		StudentID: req.StudentID,
		CourseID:  req.CourseID,
		Date:      attendanceDate,
		Status:    req.Status,
		MarkedBy:  teacherID,
	}

	if err := db.Create(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create attendance record"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Attendance marked successfully", "attendance": attendance})
}

func GetStudentAttendance(c *gin.Context) {
	studentIDStr := c.Param("student_id")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	userID := c.MustGet("user_id").(uint)
	userRole := c.MustGet("role").(string)

	// Students can only view their own attendance, teachers can view any student's attendance
	if userRole == "student" && userID != uint(studentID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own attendance"})
		return
	}

	var attendance []models.Attendance
	if err := db.Where("student_id = ?", studentID).Preload("Course").Order("date DESC").Find(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attendance": attendance})
}

func GetCourseAttendance(c *gin.Context) {
	courseIDStr := c.Param("course_id")
	courseID, err := strconv.ParseUint(courseIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid course ID"})
		return
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	attendanceDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	teacherID := c.MustGet("user_id").(uint)
	userRole := c.MustGet("role").(string)

	// Only teachers can view course attendance
	if userRole != "teacher" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only teachers can view course attendance"})
		return
	}

	// Verify teacher is assigned to the course
	var course models.Course
	if err := db.Where("id = ? AND teacher_id = ?", courseID, teacherID).First(&course).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not assigned to this course"})
		return
	}

	var attendance []models.Attendance
	if err := db.Where("course_id = ? AND date = ?", courseID, attendanceDate).Preload("Student").Preload("Course").Find(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attendance": attendance, "date": dateStr})
}

func BulkMarkAttendance(c *gin.Context) {
	var req struct {
		CourseID    uint                    `json:"course_id" binding:"required"`
		Date        string                  `json:"date" binding:"required"`
		Attendances []AttendanceRequest     `json:"attendances" binding:"required"`
	}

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

	// Parse date
	attendanceDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, attendanceReq := range req.Attendances {
		// Check if attendance already exists
		var existingAttendance models.Attendance
		if err := tx.Where("student_id = ? AND course_id = ? AND date = ?", attendanceReq.StudentID, req.CourseID, attendanceDate).First(&existingAttendance).Error; err == nil {
			// Update existing
			existingAttendance.Status = attendanceReq.Status
			existingAttendance.UpdatedAt = time.Now()
			if err := tx.Save(&existingAttendance).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attendance"})
				return
			}
		} else {
			// Create new
			attendance := models.Attendance{
				StudentID: attendanceReq.StudentID,
				CourseID:  req.CourseID,
				Date:      attendanceDate,
				Status:    attendanceReq.Status,
				MarkedBy:  teacherID,
			}
			if err := tx.Create(&attendance).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create attendance record"})
				return
			}
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit attendance records"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attendance marked successfully for all students"})
}

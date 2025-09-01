package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleStudent UserRole = "student"
	RoleTeacher UserRole = "teacher"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"unique;not null"`
	Email     string         `json:"email" gorm:"unique;not null"`
	Password  string         `json:"-" gorm:"not null"` // "-" means don't include in JSON
	FirstName string         `json:"first_name" gorm:"not null"`
	LastName  string         `json:"last_name" gorm:"not null"`
	Role      UserRole       `json:"role" gorm:"not null"`
	CourseID  *uint          `json:"course_id,omitempty"` // For teachers
	Course    *Course        `json:"course,omitempty" gorm:"foreignKey:CourseID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type Course struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Code        string         `json:"code" gorm:"unique;not null"`
	Description string         `json:"description"`
	TeacherID   *uint          `json:"teacher_id,omitempty"`
	Teacher     *User          `json:"teacher,omitempty" gorm:"foreignKey:TeacherID"`
	Students    []User         `json:"students,omitempty" gorm:"many2many:enrollments;"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type Enrollment struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	StudentID uint           `json:"student_id" gorm:"not null"`
	Student   User           `json:"student" gorm:"foreignKey:StudentID"`
	CourseID  uint           `json:"course_id" gorm:"not null"`
	Course    Course         `json:"course" gorm:"foreignKey:CourseID"`
	EnrolledAt time.Time     `json:"enrolled_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type Grade struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	StudentID uint           `json:"student_id" gorm:"not null"`
	Student   User           `json:"student" gorm:"foreignKey:StudentID"`
	CourseID  uint           `json:"course_id" gorm:"not null"`
	Course    Course         `json:"course" gorm:"foreignKey:CourseID"`
	Score     float64        `json:"score" gorm:"not null"`
	MaxScore  float64        `json:"max_score" gorm:"not null"`
	Type      string         `json:"type" gorm:"not null"` // quiz, assignment, exam, etc.
	Comments  string         `json:"comments"`
	GradedBy  uint           `json:"graded_by" gorm:"not null"`
	Teacher   User           `json:"teacher" gorm:"foreignKey:GradedBy"`
	GradedAt  time.Time      `json:"graded_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

type Attendance struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	StudentID uint           `json:"student_id" gorm:"not null"`
	Student   User           `json:"student" gorm:"foreignKey:StudentID"`
	CourseID  uint           `json:"course_id" gorm:"not null"`
	Course    Course         `json:"course" gorm:"foreignKey:CourseID"`
	Date      time.Time      `json:"date" gorm:"not null"`
	Status    string         `json:"status" gorm:"not null"` // present, absent, late
	MarkedBy  uint           `json:"marked_by" gorm:"not null"`
	Teacher   User           `json:"teacher" gorm:"foreignKey:MarkedBy"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

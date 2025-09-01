# Student Management System

A comprehensive backend system built with Go, Gin, and GORM for managing students, teachers, courses, grades, and attendance.

## Features

- **User Authentication**: JWT-based authentication for students and teachers
- **Role-based Access Control**: Different permissions for students and teachers
- **Course Management**: 3 predefined courses (Mathematics, Science, English)
- **Grade Management**: Teachers can grade students, students can view their grades
- **Attendance Tracking**: Teachers can mark attendance, students can view their records
- **Database**: MySQL database with automatic migrations

## Project Structure

```
student-management/
├── config/
│   └── database.go      # Database configuration
├── handlers/
│   ├── auth.go          # Authentication handlers
│   ├── grades.go        # Grade management handlers
│   └── attendance.go    # Attendance management handlers
├── middleware/
│   └── auth.go          # JWT authentication middleware
├── models/
│   └── user.go          # Database models
├── routes/
│   └── routes.go        # API route definitions
├── utils/
│   └── jwt.go           # JWT utility functions
├── go.mod               # Go module file
├── main.go              # Main application entry point
├── env.example          # Environment variables example
└── README.md            # This file
```

## Prerequisites

- Go 1.21 or higher
- MySQL 8.0 or higher
- Git

## Installation

### 1. Database Setup

First, create a MySQL database:

```sql
CREATE DATABASE student_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 2. Environment Configuration

Copy the example environment file and configure your database:

```bash
cp env.example .env
```

Edit `.env` with your MySQL credentials:

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=your_mysql_username
DB_PASSWORD=your_mysql_password
DB_NAME=student_management
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Public Endpoints

#### Authentication
- `POST /api/login` - User login
- `POST /api/signup` - User registration

### Protected Endpoints (Require JWT Token)

#### Student Routes
- `GET /api/student/grades/:student_id` - View student grades
- `GET /api/student/attendance/:student_id` - View student attendance

#### Teacher Routes
- `POST /api/teacher/grades` - Add/update student grade
- `GET /api/teacher/grades/course/:course_id` - View all grades for a course
- `GET /api/teacher/grades/student/:student_id` - View specific student grades
- `POST /api/teacher/attendance` - Mark individual attendance
- `POST /api/teacher/attendance/bulk` - Mark bulk attendance
- `GET /api/teacher/attendance/course/:course_id` - View course attendance
- `GET /api/teacher/attendance/student/:student_id` - View specific student attendance

#### Common Routes
- `GET /api/profile` - Get user profile information

### Health Check
- `GET /health` - System health status

## Database Schema

### Users Table
- Students and teachers with role-based access
- Teachers are assigned to specific courses

### Courses Table
- 3 predefined courses: Mathematics, Science, English
- Each course can have one teacher assigned

### Grades Table
- Student grades for different assessment types
- Tracks who graded and when

### Attendance Table
- Daily attendance records for students
- Status: present, absent, late

## Usage Examples

### 1. Create a Teacher Account
```bash
curl -X POST http://localhost:8080/api/signup \
  -H "Content-Type: application/json" \
  -d '{
    "username": "teacher1",
    "email": "teacher1@school.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "teacher",
    "course_id": 1
  }'
```

### 2. Create a Student Account
```bash
curl -X POST http://localhost:8080/api/signup \
  -H "Content-Type: application/json" \
  -d '{
    "username": "student1",
    "email": "student1@school.com",
    "password": "password123",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "student"
  }'
```

### 3. Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "teacher1",
    "password": "password123"
  }'
```

### 4. Add Grade (Teacher)
```bash
curl -X POST http://localhost:8080/api/teacher/grades \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "student_id": 2,
    "course_id": 1,
    "score": 85,
    "max_score": 100,
    "type": "quiz",
    "comments": "Good work!"
  }'
```

### 5. Mark Attendance (Teacher)
```bash
curl -X POST http://localhost:8080/api/teacher/attendance \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "student_id": 2,
    "course_id": 1,
    "date": "2024-01-15",
    "status": "present"
  }'
```

### 6. View Grades (Student)
```bash
curl -X GET http://localhost:8080/api/student/grades/2 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Security Features

- **Password Hashing**: Bcrypt for secure password storage
- **JWT Tokens**: Secure authentication with expiration
- **Role-based Access**: Different endpoints for different user roles
- **Input Validation**: Request validation and sanitization
- **CORS Support**: Cross-origin resource sharing enabled

## Configuration

The system uses environment variables for configuration:
- **Database**: MySQL with configurable host, port, user, password, and database name
- **JWT Secret**: Configurable secret key for token signing
- **Port**: Configurable server port (default: 8080)

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | MySQL host | localhost |
| `DB_PORT` | MySQL port | 3306 |
| `DB_USER` | MySQL username | root |
| `DB_PASSWORD` | MySQL password | password |
| `DB_NAME` | MySQL database name | student_management |
| `JWT_SECRET` | JWT signing secret | your-secret-key-change-in-production |
| `PORT` | Server port | 8080 |

## Development

### Adding New Features
1. Create models in `models/` directory
2. Add handlers in `handlers/` directory
3. Update routes in `routes/routes.go`
4. Add middleware if needed

### Database Migrations
The system automatically migrates database schema on startup. To add new fields:
1. Update the model struct
2. Restart the application

## Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Support

For issues and questions, please create an issue in the repository.

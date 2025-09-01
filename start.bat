@echo off
echo Student Management System
echo ========================
echo.

echo Setting up environment variables...
set DB_HOST=localhost
set DB_PORT=3306
set DB_USER=root

echo.
echo Enter your MySQL root password:
set /p DB_PASSWORD=

set DB_NAME=student_management
set JWT_SECRET=your-secret-key-change-in-production
set PORT=8080

echo.
echo Database Configuration:
echo   Host: %DB_HOST%
echo   Port: %DB_PORT%
echo   User: %DB_USER%
echo   Database: %DB_NAME%
echo.

echo Starting the application...
echo Server will be available at: http://localhost:%PORT%
echo.

go run main.go

pause

# Student Management System Startup Script
Write-Host "Student Management System" -ForegroundColor Green
Write-Host "========================" -ForegroundColor Green
Write-Host ""

Write-Host "Setting up environment variables..." -ForegroundColor Yellow
$env:DB_HOST = "localhost"
$env:DB_PORT = "3306"
$env:DB_USER = "root"

Write-Host ""
Write-Host "Enter your MySQL root password:" -ForegroundColor Yellow
$env:DB_PASSWORD = Read-Host -AsSecureString | ConvertFrom-SecureString -AsPlainText

$env:DB_NAME = "student_management"
$env:JWT_SECRET = "your-secret-key-change-in-production"
$env:PORT = "8080"

Write-Host ""
Write-Host "Database Configuration:" -ForegroundColor Cyan
Write-Host "  Host: $env:DB_HOST"
Write-Host "  Port: $env:DB_PORT"
Write-Host "  User: $env:DB_USER"
Write-Host "  Database: $env:DB_NAME"
Write-Host ""

Write-Host "Starting the application..." -ForegroundColor Yellow
Write-Host "Server will be available at: http://localhost:$env:PORT" -ForegroundColor Green
Write-Host ""

try {
    go run main.go
}
catch {
    Write-Host "Error starting application: $_" -ForegroundColor Red
}

Write-Host "Press any key to continue..."
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")

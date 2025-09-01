# MySQL Setup Guide for Student Management System

This guide will help you set up MySQL for the Student Management System.

## Prerequisites

- MySQL 8.0 or higher installed and running
- Go 1.21 or higher
- Access to MySQL command line or a MySQL client

## Step 1: Install MySQL

### Windows

1. Download MySQL Installer from [MySQL Downloads](https://dev.mysql.com/downloads/installer/)
2. Run the installer and follow the setup wizard
3. Remember the root password you set during installation

### macOS

```bash
# Using Homebrew
brew install mysql

# Start MySQL service
brew services start mysql
```

### Linux (Ubuntu/Debian)

```bash
sudo apt update
sudo apt install mysql-server

# Secure the installation
sudo mysql_secure_installation
```

## Step 2: Create Database

1. Connect to MySQL:

```bash
mysql -u root -p
```

2. Create the database:

```sql
CREATE DATABASE student_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

3. Verify the database was created:

```sql
SHOW DATABASES;
```

4. Exit MySQL:

```sql
EXIT;
```

## Step 3: Configure Environment

1. Copy the example environment file:

```bash
cp env.example .env
```

2. Edit `.env` with your MySQL credentials:

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_actual_mysql_password
DB_NAME=student_management
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
```

## Step 4: Install Dependencies

```bash
go mod tidy
```

## Step 5: Run the Application

### Option 1: Using the startup script

```bash
# Windows
start.bat

# PowerShell
.\start.ps1
```

### Option 2: Manual environment setup

```bash
# Windows Command Prompt
set DB_HOST=localhost
set DB_PORT=3306
set DB_USER=root
set DB_PASSWORD=your_password
set DB_NAME=student_management
go run main.go

# PowerShell
$env:DB_HOST="localhost"
$env:DB_PORT="3306"
$env:DB_USER="root"
$env:DB_PASSWORD="your_password"
$env:DB_NAME="student_management"
go run main.go

# Linux/macOS
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=student_management
go run main.go
```

## Step 6: Verify Setup

1. Check the application logs for successful database connection
2. Test the health endpoint: `http://localhost:8080/health`
3. The application will automatically create all necessary tables

## Troubleshooting

### Common Issues

1. **Connection Refused**

   - Ensure MySQL service is running
   - Check if MySQL is listening on the correct port (3306)

2. **Access Denied**

   - Verify username and password in `.env`
   - Ensure the user has access to the `student_management` database

3. **Database Not Found**

   - Run the database creation script: `setup_database.sql`
   - Check if the database name in `.env` matches the created database

4. **Port Already in Use**
   - Change the PORT in `.env` to an available port
   - Or stop the service using the current port

### MySQL Commands for Debugging

```sql
-- Check MySQL status
SHOW PROCESSLIST;

-- Check user privileges
SHOW GRANTS FOR 'root'@'localhost';

-- Check database
USE student_management;
SHOW TABLES;

-- Check table structure
DESCRIBE users;
```

## Security Considerations

1. **Change Default Passwords**: Always change the default MySQL root password
2. **Create Dedicated User**: Consider creating a dedicated user for the application
3. **Limit Network Access**: Restrict MySQL access to localhost in production
4. **Regular Updates**: Keep MySQL updated with security patches

## Production Deployment

For production environments:

1. Use environment variables instead of `.env` files
2. Implement proper MySQL user management
3. Configure MySQL for performance and security
4. Set up regular backups
5. Monitor database performance

## Support

If you encounter issues:

1. Check the application logs for error messages
2. Verify MySQL connection parameters
3. Ensure all prerequisites are met
4. Check the troubleshooting section above


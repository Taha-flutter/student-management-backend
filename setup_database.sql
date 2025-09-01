-- Student Management System Database Setup
-- Run this script in MySQL to create the database

-- Create database with proper character set
CREATE DATABASE IF NOT EXISTS student_management 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

-- Use the database
USE student_management;

-- Note: The Go application will automatically create all tables using GORM migrations
-- This script just sets up the database structure

-- You can verify the database was created with:
-- SHOW DATABASES;

-- To see the tables after running the application:
-- SHOW TABLES;

-- To see the structure of a specific table:
-- DESCRIBE users;
-- DESCRIBE courses;
-- DESCRIBE grades;
-- DESCRIBE attendance;
-- DESCRIBE enrollments;

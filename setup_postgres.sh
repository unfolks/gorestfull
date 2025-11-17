#!/bin/bash

# PostgreSQL Setup Script for Category REST API
# This script sets up PostgreSQL database and user for the Go REST API

# Configuration
DB_NAME="gorestfull"
DB_USER="admin"
DB_PASSWORD="password123"
DB_HOST="localhost"
DB_PORT="5432"

echo "Setting up PostgreSQL database for Category REST API..."
echo "Database: $DB_NAME"
echo "User: $DB_USER"
echo "Host: $DB_HOST:$DB_PORT"
echo ""

# Check if PostgreSQL is installed and running
if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    echo "   On macOS: brew install postgresql"
    echo "   On Ubuntu: sudo apt-get install postgresql"
    echo "   On CentOS/RHEL: sudo yum install postgresql-server"
    exit 1
fi

# Check if PostgreSQL service is running
if ! pg_isready -h $DB_HOST -p $DB_PORT &> /dev/null; then
    echo "❌ PostgreSQL service is not running. Please start PostgreSQL service."
    echo "   On macOS: brew services start postgresql"
    echo "   On Linux: sudo systemctl start postgresql"
    exit 1
fi

echo "✅ PostgreSQL is running"

# Connect as superuser (assuming 'postgres' user exists)
# Note: You may need to run this script with sudo or as postgres user
echo "Creating database user and database..."

# Create user if it doesn't exist
psql -h $DB_HOST -p $DB_PORT -U postgres -c "CREATE USER $DB_USER WITH PASSWORD '$DB_PASSWORD';" 2>/dev/null && echo "✅ User '$DB_USER' created" || echo "ℹ️  User '$DB_USER' already exists"

# Grant privileges
psql -h $DB_HOST -p $DB_PORT -U postgres -c "ALTER USER $DB_USER CREATEDB;" 2>/dev/null && echo "✅ Granted CREATEDB privilege to user '$DB_USER'"

# Create database if it doesn't exist
psql -h $DB_HOST -p $DB_PORT -U postgres -c "CREATE DATABASE $DB_NAME OWNER $DB_USER;" 2>/dev/null && echo "✅ Database '$DB_NAME' created" || echo "ℹ️  Database '$DB_NAME' already exists"

# Grant all privileges on the database
psql -h $DB_HOST -p $DB_PORT -U postgres -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;" 2>/dev/null

echo ""
echo "✅ Database setup completed!"
echo ""
echo "Now run the database schema:"
echo "psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f database.sql"
echo ""
echo "Or manually execute the SQL commands in database.sql"
echo ""
echo "Then start the API server:"
echo "go run main.go"

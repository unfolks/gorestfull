# Database Setup Guide

## Quick Setup Steps

### 1. Install PostgreSQL (if not already installed)
```bash
# On macOS
brew install postgresql
brew services start postgresql

# On Ubuntu/Debian
sudo apt-get install postgresql
sudo systemctl start postgresql

# On Windows
# Download and install from https://www.postgresql.org/download/windows/
```

### 2. Run the Setup Script
```bash
chmod +x setup_postgres.sh
./setup_postgres.sh
```

### 3. Create Database Schema
```bash
psql -h localhost -p 5432 -U admin -d gorestfull -f database.sql
```

### 4. Start the API Server
```bash
go run main.go
```

## Manual Setup (if script fails)

### 1. Connect to PostgreSQL as superuser
```bash
psql -U postgres
```

### 2. Create user and database
```sql
CREATE USER admin WITH PASSWORD 'password123';
ALTER USER admin CREATEDB;
CREATE DATABASE gorestfull OWNER admin;
GRANT ALL PRIVILEGES ON DATABASE gorestfull TO admin;
\q
```

### 3. Create tables
```bash
psql -h localhost -p 5432 -U admin -d gorestfull
```

Then run the SQL commands from `database.sql`:
```sql
DROP TABLE IF EXISTS category;
CREATE TABLE category (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_name ON category (name);

INSERT INTO category (name) VALUES
    ('Electronics'),
    ('Books'),
    ('Clothing'),
    ('Home & Garden'),
    ('Sports & Outdoors');
```

## Troubleshooting

### "driver: bad connection" Error
1. **Check if PostgreSQL is running:**
   ```bash
   pg_isready -h localhost -p 5432
   ```

2. **Verify database exists:**
   ```bash
   psql -h localhost -p 5432 -U admin -d gorestfull -c "\dt"
   ```

3. **Check connection manually:**
   ```bash
   psql -h localhost -p 5432 -U admin -d gorestfull
   ```

### Common Issues
- **PostgreSQL not running**: Start the PostgreSQL service
- **Wrong credentials**: Verify username/password in `app/database.go`
- **Database doesn't exist**: Run the setup script or create manually
- **Port conflict**: PostgreSQL might be running on a different port

### Connection String
The application connects using:
```
postgres://admin:password123@localhost:5432/gorestfull?sslmode=disable
```

Make sure these match your PostgreSQL setup.

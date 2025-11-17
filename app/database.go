package app

import (
	"database/sql"
	"fmt"
	"go-rest-api/helper"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func NewDB() *sql.DB {
	// Database configuration for PostgreSQL
	// Format: postgres://username:password@host:port/database?sslmode=disable
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "admin")
	dbPassword := getEnv("DB_PASSWORD", "password123")
	dbName := getEnv("DB_NAME", "gorestfull")
	dbSSLMode := getEnv("DB_SSLMODE", "disable")

	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser, dbPassword, dbHost, dbPort, dbName, dbSSLMode)

	db, err := sql.Open("postgres", connectionString)
	helper.PanicIfError(err)

	// Configure connection pool
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Test connection
	err = db.Ping()
	helper.PanicIfError(err)

	return db
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

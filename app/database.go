package app

import (
	"database/sql"
	"go-rest-api/helper"
	"time"

	_ "github.com/lib/pq"
)

func NewDB() *sql.DB {
	// Database configuration for PostgreSQL
	// Format: postgres://username:password@host:port/database?sslmode=disable
	db, err := sql.Open("postgres", "postgres://admin:password123@localhost:5432/gorestfull?sslmode=disable")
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

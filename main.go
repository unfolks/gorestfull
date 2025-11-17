package main

import (
	"fmt"
	"go-rest-api/app"
	"go-rest-api/controller"
	"go-rest-api/repository"
	"go-rest-api/service"
	"log"
	"net/http"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using default environment variables")
	}

	// Initialize database
	db := app.NewDB()
	defer db.Close()

	// Initialize validator
	validate := validator.New()

	// Initialize repository
	categoryRepository := repository.NewCategoryRepositoryImpl()

	// Initialize service
	categoryService := service.NewCategoryServiceImpl(categoryRepository, db, validate)

	// Initialize controller
	categoryController := controller.NewCategoryControllerImpl(categoryService)

	// Initialize router
	router := app.NewRouter(categoryController)

	// Get server configuration from environment variables
	serverHost := getEnv("SERVER_HOST", "localhost")
	serverPort := getEnv("SERVER_PORT", "3001")
	serverAddr := fmt.Sprintf("%s:%s", serverHost, serverPort)

	// Start server
	server := &http.Server{
		Addr:    serverAddr,
		Handler: router,
	}

	fmt.Printf("Server starting on http://%s\n", serverAddr)
	fmt.Println("API endpoints:")
	fmt.Println("GET    /api/categories     - Get all categories")
	fmt.Println("GET    /api/categories/:id - Get category by ID")
	fmt.Println("POST   /api/categories     - Create new category")
	fmt.Println("PUT    /api/categories/:id - Update category")
	fmt.Println("DELETE /api/categories/:id - Delete category")

	log.Fatal(server.ListenAndServe())
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

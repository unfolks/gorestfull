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

	// ==================== DEPENDENCY INJECTION ====================
	// Urutan: Repository -> Service -> Controller -> Router
	// Setiap layer hanya tahu tentang interface, bukan implementasi konkret

	// Initialize repositories
	categoryRepository := repository.NewCategoryRepositoryImpl()
	productRepository := repository.NewProductRepositoryImpl()

	// Initialize services
	// Service butuh: Repository, DB, Validator
	categoryService := service.NewCategoryServiceImpl(categoryRepository, db, validate)
	productService := service.NewProductServiceImpl(productRepository, categoryRepository, db, validate)
	// ProductService juga butuh CategoryRepository untuk validasi category_id

	// Initialize controllers
	// Controller hanya butuh: Service (tidak tahu tentang DB atau Repository)
	categoryController := controller.NewCategoryControllerImpl(categoryService)
	productController := controller.NewProductControllerImpl(productService)

	// Initialize router
	// Router terima semua controllers dan mapping ke routes
	router := app.NewRouter(categoryController, productController)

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
	fmt.Println("\n========================================")
	fmt.Println("         API ENDPOINTS")
	fmt.Println("========================================")
	fmt.Println("\nCategory Endpoints:")
	fmt.Println("  GET    /api/categories     - Get all categories")
	fmt.Println("  GET    /api/categories/:id - Get category by ID")
	fmt.Println("  POST   /api/categories     - Create new category")
	fmt.Println("  PUT    /api/categories/:id - Update category")
	fmt.Println("  DELETE /api/categories/:id - Delete category")
	fmt.Println("\nProduct Endpoints:")
	fmt.Println("  GET    /api/products       - Get all products")
	fmt.Println("  GET    /api/products/:id   - Get product by ID")
	fmt.Println("  POST   /api/products       - Create new product")
	fmt.Println("  PUT    /api/products/:id   - Update product")
	fmt.Println("  DELETE /api/products/:id   - Delete product")
	fmt.Println("\n========================================\n")

	log.Fatal(server.ListenAndServe())
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

package main

import (
	"fmt"
	"go-rest-api/app"
	"go-rest-api/controller"
	"go-rest-api/repository"
	"go-rest-api/service"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
)

func main() {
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

	// Start server
	server := &http.Server{
		Addr:    "localhost:3001",
		Handler: router,
	}

	fmt.Println("Server starting on http://localhost:3001")
	fmt.Println("API endpoints:")
	fmt.Println("GET    /api/categories     - Get all categories")
	fmt.Println("GET    /api/categories/:id - Get category by ID")
	fmt.Println("POST   /api/categories     - Create new category")
	fmt.Println("PUT    /api/categories/:id - Update category")
	fmt.Println("DELETE /api/categories/:id - Delete category")

	log.Fatal(server.ListenAndServe())
}

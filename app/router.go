package app

import (
	"go-rest-api/controller"
	"go-rest-api/exception"

	"github.com/julienschmidt/httprouter"
)

// NewRouter membuat dan mengkonfigurasi router dengan semua routes
// Parameter: Controller untuk setiap resource (category, product, dll)
// Return: Configured router siap digunakan
func NewRouter(
	categoryController controller.CategoryController,
	productController controller.ProductController,
) *httprouter.Router {
	router := httprouter.New()

	// Category routes
	router.GET("/api/categories", categoryController.FindAll)
	router.GET("/api/categories/:id", categoryController.FindById)
	router.POST("/api/categories", categoryController.Create)
	router.PUT("/api/categories/:id", categoryController.Update)
	router.DELETE("/api/categories/:id", categoryController.Delete)

	// Product routes
	router.GET("/api/products", productController.FindAll)           // Get all products
	router.GET("/api/products/:id", productController.FindById)      // Get product by ID
	router.POST("/api/products", productController.Create)           // Create new product
	router.PUT("/api/products/:id", productController.Update)        // Update existing product
	router.DELETE("/api/products/:id", productController.Delete)     // Delete product

	// Custom error handler
	// Semua panic yang terjadi di controller/service akan di-catch di sini
	// Dan dikonversi menjadi HTTP response yang proper
	router.PanicHandler = exception.ErrorHandler

	return router
}

package service

import (
	"context"
	"database/sql"
	"go-rest-api/exception"
	"go-rest-api/helper"
	"go-rest-api/model/domain"
	"go-rest-api/model/web"
	"go-rest-api/repository"

	"github.com/go-playground/validator/v10"
)

// ProductServiceImpl adalah implementasi dari interface ProductService
// Struct ini berisi business logic untuk product management
type ProductServiceImpl struct {
	ProductRepository  repository.ProductRepository // Dependency untuk database operations
	CategoryRepository repository.CategoryRepository // Dependency untuk validasi category
	DB                 *sql.DB                       // Database connection untuk transaction
	Validate           *validator.Validate           // Validator untuk request validation
}

// NewProductServiceImpl adalah constructor untuk membuat instance ProductServiceImpl
// Menggunakan Dependency Injection pattern: semua dependency dikirim dari luar
func NewProductServiceImpl(
	productRepository repository.ProductRepository,
	categoryRepository repository.CategoryRepository,
	db *sql.DB,
	validate *validator.Validate,
) ProductService {
	return &ProductServiceImpl{
		ProductRepository:  productRepository,
		CategoryRepository: categoryRepository,
		DB:                 db,
		Validate:           validate,
	}
}

// Create membuat product baru
func (service *ProductServiceImpl) Create(ctx context.Context, request web.ProductCreateRequest) web.ProductResponse {
	// STEP 1: Validasi request menggunakan struct tags (validate:"required", dll)
	err := service.Validate.Struct(request)
	helper.PanicIfError(err)

	// STEP 2: Begin database transaction
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	// defer: akan dieksekusi setelah function return
	// CommitOrRollback: commit jika sukses, rollback jika panic
	defer helper.CommitOrRollback(tx)

	// STEP 3: Business Logic - Validasi apakah category_id valid
	// Cek apakah category dengan ID tersebut exist di database
	_, err = service.CategoryRepository.FindById(ctx, tx, request.CategoryId)
	if err != nil {
		// Jika category tidak ditemukan, throw error
		panic(exception.NewNotFoundError("Category not found"))
	}

	// STEP 4: Konversi dari Web Model (Request) ke Domain Model
	product := domain.Product{
		Name:        request.Name,
		Price:       request.Price,
		Quantity:    request.Quantity,
		CategoryId:  request.CategoryId,
		Description: request.Description,
		// Id tidak perlu diset karena auto-increment
		// CreatedAt dan UpdatedAt dihandle oleh database (DEFAULT CURRENT_TIMESTAMP)
	}

	// STEP 5: Simpan ke database via repository
	product = service.ProductRepository.Save(ctx, tx, product)

	// STEP 6: Konversi dari Domain Model ke Web Model (Response)
	// Helper function ini memfilter field yang dikembalikan ke user
	return helper.ToProductResponse(product)
}

// Update mengupdate product yang sudah ada
func (service *ProductServiceImpl) Update(ctx context.Context, request web.ProductUpdateRequest) web.ProductResponse {
	// STEP 1: Validasi request
	err := service.Validate.Struct(request)
	helper.PanicIfError(err)

	// STEP 2: Begin transaction
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// STEP 3: Validasi apakah product dengan ID tersebut exist
	product, err := service.ProductRepository.FindById(ctx, tx, request.Id)
	if err != nil {
		panic(exception.NewNotFoundError("Product not found"))
	}

	// STEP 4: Validasi apakah category_id baru valid (jika user ganti category)
	_, err = service.CategoryRepository.FindById(ctx, tx, request.CategoryId)
	if err != nil {
		panic(exception.NewNotFoundError("Category not found"))
	}

	// STEP 5: Update field-field dari product dengan data baru dari request
	product.Name = request.Name
	product.Price = request.Price
	product.Quantity = request.Quantity
	product.CategoryId = request.CategoryId
	product.Description = request.Description
	// UpdatedAt akan di-update otomatis oleh SQL query (updated_at = CURRENT_TIMESTAMP)

	// STEP 6: Save perubahan ke database
	product = service.ProductRepository.Update(ctx, tx, product)

	// STEP 7: Return response
	return helper.ToProductResponse(product)
}

// Delete menghapus product
func (service *ProductServiceImpl) Delete(ctx context.Context, productId int) {
	// STEP 1: Begin transaction
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// STEP 2: Cek apakah product exist
	product, err := service.ProductRepository.FindById(ctx, tx, productId)
	if err != nil {
		panic(exception.NewNotFoundError("Product not found"))
	}

	// STEP 3: Delete product
	service.ProductRepository.Delete(ctx, tx, product)
	// Tidak return apa-apa karena void function
}

// FindById mencari product by ID
func (service *ProductServiceImpl) FindById(ctx context.Context, productId int) web.ProductResponse {
	// STEP 1: Begin transaction (read operation juga perlu transaction untuk consistency)
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// STEP 2: Cari product
	product, err := service.ProductRepository.FindById(ctx, tx, productId)
	if err != nil {
		panic(exception.NewNotFoundError("Product not found"))
	}

	// STEP 3: Return response
	return helper.ToProductResponse(product)
}

// FindAll mengambil semua product
func (service *ProductServiceImpl) FindAll(ctx context.Context) []web.ProductResponse {
	// STEP 1: Begin transaction
	tx, err := service.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// STEP 2: Ambil semua products dari database
	products := service.ProductRepository.FindAll(ctx, tx)

	// STEP 3: Konversi semua products ke ProductResponse
	// Helper function ini loop semua products dan konversi satu-satu
	return helper.ToProductResponses(products)
}

// PENJELASAN PENTING:
//
// 1. DEPENDENCY INJECTION
//    - ProductRepository, CategoryRepository, DB, Validate semuanya di-inject dari luar
//    - Tidak create instance sendiri di dalam service
//    - Benefit: Mudah testing (bisa inject mock), loose coupling
//
// 2. TRANSACTION MANAGEMENT
//    - Semua operasi database dibungkus dalam transaction
//    - defer CommitOrRollback: Otomatis commit jika sukses, rollback jika panic
//    - Contoh: Jika validasi category gagal setelah product di-insert, semua di-rollback
//
// 3. BUSINESS LOGIC VALIDATION
//    - Service layer adalah tempat validasi business rules
//    - Contoh: Category harus exist sebelum create product
//    - Repository tidak peduli validasi, hanya simpan data
//
// 4. ERROR HANDLING
//    - Menggunakan panic dengan custom exception (NotFoundError)
//    - Panic akan di-catch oleh error handler middleware
//    - Response error yang konsisten ke user
//
// 5. KONVERSI MODEL
//    - Request (dari user) -> Domain Model (untuk database)
//    - Domain Model (dari database) -> Response (untuk user)
//    - Pemisahan ini memberikan kontrol penuh atas data yang dikirim/diterima

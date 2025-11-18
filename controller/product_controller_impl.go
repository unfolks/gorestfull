package controller

import (
	"go-rest-api/helper"
	"go-rest-api/model/web"
	"go-rest-api/service"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

// ProductControllerImpl adalah implementasi dari interface ProductController
// Struct ini handle HTTP requests dan responses untuk product endpoints
type ProductControllerImpl struct {
	ProductService service.ProductService // Dependency ke service layer
}

// NewProductControllerImpl adalah constructor untuk membuat instance ProductControllerImpl
// Return: Interface ProductController (bukan struct langsung) untuk Dependency Injection
func NewProductControllerImpl(productService service.ProductService) ProductController {
	return &ProductControllerImpl{
		ProductService: productService,
	}
}

// Create handles POST /api/products
func (controller *ProductControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// STEP 1: Parse JSON request body ke struct ProductCreateRequest
	productCreateRequest := web.ProductCreateRequest{}
	helper.ReadFromRequestBody(request, &productCreateRequest)
	// ReadFromRequestBody akan:
	// - Decode JSON dari request.Body
	// - Unmarshal ke struct productCreateRequest
	// - Panic jika JSON invalid (akan di-catch oleh error handler middleware)

	// STEP 2: Panggil service untuk create product
	// Service akan validasi, simpan ke database, dan return response
	productResponse := controller.ProductService.Create(request.Context(), productCreateRequest)

	// STEP 3: Buat web response dengan format standar
	webResponse := web.WebResponse{
		Code:   201,          // HTTP 201 Created
		Status: "success",
		Data:   productResponse,
	}

	// STEP 4: Set HTTP status code
	writer.WriteHeader(http.StatusCreated) // 201

	// STEP 5: Encode response struct ke JSON dan kirim ke client
	helper.WriteToResponseBody(writer, webResponse)
	// WriteToResponseBody akan:
	// - Set Content-Type: application/json
	// - Marshal struct ke JSON
	// - Write ke response body
}

// Update handles PUT /api/products/:id
func (controller *ProductControllerImpl) Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// STEP 1: Parse JSON request body
	productUpdateRequest := web.ProductUpdateRequest{}
	helper.ReadFromRequestBody(request, &productUpdateRequest)

	// STEP 2: Extract ID dari path parameter
	// Path: /api/products/123 -> params.ByName("id") = "123"
	productId := params.ByName("id")

	// STEP 3: Convert string ID ke integer
	id, err := strconv.Atoi(productId)
	helper.PanicIfError(err)
	// Atoi: ASCII to Integer
	// Jika productId bukan angka valid, akan error dan panic

	// STEP 4: Set ID ke request (karena ID dari path, bukan dari body)
	productUpdateRequest.Id = id

	// STEP 5: Panggil service untuk update
	productResponse := controller.ProductService.Update(request.Context(), productUpdateRequest)

	// STEP 6: Buat dan kirim response
	webResponse := web.WebResponse{
		Code:   200,          // HTTP 200 OK
		Status: "success",
		Data:   productResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// Delete handles DELETE /api/products/:id
func (controller *ProductControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// STEP 1: Extract dan convert ID dari path parameter
	productId := params.ByName("id")
	id, err := strconv.Atoi(productId)
	helper.PanicIfError(err)

	// STEP 2: Panggil service untuk delete
	controller.ProductService.Delete(request.Context(), id)
	// Delete tidak return apa-apa (void function)

	// STEP 3: Kirim success response (tanpa data)
	webResponse := web.WebResponse{
		Code:   200,          // HTTP 200 OK
		Status: "success",
		// Data tidak diset karena tidak ada data yang perlu dikembalikan
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// FindById handles GET /api/products/:id
func (controller *ProductControllerImpl) FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// STEP 1: Extract dan convert ID
	productId := params.ByName("id")
	id, err := strconv.Atoi(productId)
	helper.PanicIfError(err)

	// STEP 2: Panggil service untuk find by ID
	productResponse := controller.ProductService.FindById(request.Context(), id)

	// STEP 3: Kirim response dengan data product
	webResponse := web.WebResponse{
		Code:   200,          // HTTP 200 OK
		Status: "success",
		Data:   productResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// FindAll handles GET /api/products
func (controller *ProductControllerImpl) FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	// STEP 1: Panggil service untuk find all
	productResponses := controller.ProductService.FindAll(request.Context())
	// Tidak perlu parse body atau path params karena FindAll tidak butuh parameter

	// STEP 2: Kirim response dengan array products
	webResponse := web.WebResponse{
		Code:   200,          // HTTP 200 OK
		Status: "success",
		Data:   productResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// PENJELASAN PENTING:
//
// 1. HTTP STATUS CODES
//    - 200 OK: Request berhasil (GET, PUT, DELETE)
//    - 201 Created: Resource baru berhasil dibuat (POST)
//    - 400 Bad Request: Invalid request (handled by middleware)
//    - 404 Not Found: Resource tidak ditemukan (handled by middleware via panic NotFoundError)
//    - 500 Internal Server Error: Server error (handled by middleware)
//
// 2. STANDARD RESPONSE FORMAT
//    {
//      "code": 200,
//      "status": "success",
//      "data": { ... }
//    }
//    Format konsisten untuk semua endpoints
//
// 3. ERROR HANDLING
//    - Controller tidak handle error secara eksplisit
//    - Semua error di-panic (PanicIfError, panic(exception.NewNotFoundError))
//    - Middleware error handler akan catch panic dan convert ke HTTP response
//    - Benefit: Controller code lebih clean, error handling terpusat
//
// 4. CONTEXT
//    - request.Context() dikirim ke service
//    - Digunakan untuk timeout dan cancellation
//    - Jika user cancel request, context akan dibatalkan dan query ke database juga dibatalkan
//
// 5. DEPENDENCY INJECTION
//    - Controller hanya punya dependency ke ProductService (interface)
//    - Tidak langsung akses database atau repository
//    - Benefit: Loose coupling, mudah testing (bisa inject mock service)

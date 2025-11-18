package controller

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

// ProductController adalah interface untuk HTTP request handlers
// Setiap method di sini akan di-mapping ke route tertentu
//
// TANGGUNG JAWAB CONTROLLER:
// 1. Menerima HTTP Request
// 2. Parse request body (JSON) menjadi struct
// 3. Extract path parameters (contoh: :id dari /api/products/:id)
// 4. Panggil service layer untuk business logic
// 5. Kirim HTTP Response dengan status code yang sesuai
//
// CONTROLLER TIDAK BOLEH:
// - Berisi business logic (itu tanggung jawab service)
// - Langsung akses database (itu tanggung jawab repository)
// - Validasi data (itu tanggung jawab service dengan validator)

type ProductController interface {
	// Create handles POST /api/products
	// Parameter:
	//   - writer: untuk menulis HTTP response
	//   - request: HTTP request dari user (berisi JSON body)
	//   - params: path parameters (untuk route ini tidak ada, tapi tetap perlu untuk interface consistency)
	Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params)

	// Update handles PUT /api/products/:id
	// Parameter sama dengan Create
	// params: berisi id dari path /api/products/:id
	Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params)

	// Delete handles DELETE /api/products/:id
	// params: berisi id dari path /api/products/:id
	Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params)

	// FindById handles GET /api/products/:id
	// params: berisi id dari path /api/products/:id
	FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params)

	// FindAll handles GET /api/products
	// Mengambil semua products
	FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}

// MENGAPA MENGGUNAKAN httprouter.Params?
// - httprouter adalah router library yang digunakan
// - Params berisi path parameters seperti :id, :name, dll
// - Contoh: /api/products/123 -> params.ByName("id") = "123"

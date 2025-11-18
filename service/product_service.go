package service

import (
	"context"
	"go-rest-api/model/web"
)

// ProductService adalah interface untuk business logic layer
// Layer ini berada di antara Controller dan Repository
//
// TANGGUNG JAWAB SERVICE LAYER:
// 1. Validasi business rules (contoh: cek apakah category_id valid)
// 2. Transformasi data: Domain Model <-> Web Model
// 3. Manage database transaction (begin, commit, rollback)
// 4. Orchestration: Memanggil multiple repository jika diperlukan
//
// MENGAPA TIDAK RETURN DOMAIN MODEL?
// - Domain model adalah representasi tabel database (bisa ada data sensitif)
// - Web model adalah data yang aman dikembalikan ke user (filtered)
// - Contoh: Domain punya field "cost_price", tapi user tidak perlu tahu

type ProductService interface {
	// Create membuat product baru
	// Parameter: Request dari user (tidak ada ID karena auto-generate)
	// Return: Response yang aman dikirim ke user
	Create(ctx context.Context, request web.ProductCreateRequest) web.ProductResponse

	// Update mengupdate product yang sudah ada
	// Parameter: Request dari user (ada ID untuk tahu product mana yang diupdate)
	// Return: Response yang sudah diupdate
	Update(ctx context.Context, request web.ProductUpdateRequest) web.ProductResponse

	// Delete menghapus product
	// Parameter: hanya productId (tidak perlu return apa-apa kalau berhasil)
	Delete(ctx context.Context, productId int)

	// FindById mencari product by ID
	// Return: Single ProductResponse
	FindById(ctx context.Context, productId int) web.ProductResponse

	// FindAll mengambil semua product
	// Return: Array/slice of ProductResponse
	FindAll(ctx context.Context) []web.ProductResponse
}

// PERBEDAAN SERVICE vs REPOSITORY:
//
// REPOSITORY:
// - Bekerja dengan Domain Model (representasi tabel)
// - Hanya berisi query SQL, tidak ada business logic
// - Tidak tahu apa itu "valid" atau "invalid", hanya simpan/ambil data
//
// SERVICE:
// - Bekerja dengan Web Model (Request/Response)
// - Berisi business logic dan validasi
// - Tahu aturan bisnis: "category harus exist", "price > 0", dll
// - Manage transaction (begin, commit, rollback)

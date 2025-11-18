package repository

import (
	"context"
	"database/sql"
	"go-rest-api/model/domain"
)

// ProductRepository adalah kontrak/interface untuk operasi database product
// Interface ini mendefinisikan method apa saja yang harus diimplementasikan

// Mengapa menggunakan interface?
// - Memudahkan testing (bisa buat mock repository)
// - Loose coupling (tidak tergantung pada implementasi spesifik)
// - Bisa ganti implementasi tanpa ubah code yang menggunakan interface ini

type ProductRepository interface {
	// Save menyimpan product baru ke database
	// Parameter:
	//   - ctx: Context untuk timeout/cancellation
	//   - tx: Database transaction (untuk ACID compliance)
	//   - product: Data product yang akan disimpan
	// Return: Product yang sudah tersimpan (dengan ID yang sudah di-generate)
	Save(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product

	// Update mengupdate data product yang sudah ada
	// Parameter sama dengan Save
	// Return: Product yang sudah diupdate
	Update(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product

	// Delete menghapus product dari database
	// Parameter:
	//   - ctx: Context
	//   - tx: Database transaction
	//   - product: Product yang akan dihapus (hanya butuh ID-nya)
	Delete(ctx context.Context, tx *sql.Tx, product domain.Product)

	// FindById mencari product berdasarkan ID
	// Return: (product, error)
	//   - error tidak nil jika product tidak ditemukan
	FindById(ctx context.Context, tx *sql.Tx, productId int) (domain.Product, error)

	// FindAll mengambil semua product dari database
	// Return: Slice/array berisi semua product
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Product
}

// Mengapa pakai *sql.Tx (transaction)?
// - Untuk memastikan konsistensi data (ACID)
// - Jika ada error, bisa rollback semua perubahan
// - Contoh: Insert product + update stock category -> jika salah satu gagal, kedua-duanya di-rollback

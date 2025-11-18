package domain

import "time"

// Product adalah representasi dari tabel product di database
// Struct ini adalah domain model yang merepresentasikan struktur data asli
type Product struct {
	Id          int       // Primary key
	Name        string    // Nama produk
	Price       float64   // Harga produk (menggunakan float64 untuk DECIMAL)
	Quantity    int       // Stok/jumlah produk
	CategoryId  int       // Foreign key ke tabel category
	Description string    // Deskripsi produk
	CreatedAt   time.Time // Waktu data dibuat
	UpdatedAt   time.Time // Waktu data diupdate terakhir
}

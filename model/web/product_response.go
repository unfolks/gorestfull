package web

// ProductResponse adalah model yang dikembalikan ke user
// Digunakan untuk response dari API (GET, POST, PUT)
// TIDAK mengembalikan semua field dari domain model (filtering data)
type ProductResponse struct {
	Id          int     `json:"id"`                    // ID produk
	Name        string  `json:"name"`                  // Nama produk
	Price       float64 `json:"price"`                 // Harga produk
	Quantity    int     `json:"quantity"`              // Stok produk
	CategoryId  int     `json:"category_id"`           // ID kategori
	Description string  `json:"description,omitempty"` // Deskripsi (omitempty: jika kosong tidak muncul di JSON)
}

// Mengapa tidak return CreatedAt dan UpdatedAt?
// - Bisa saja ditambahkan jika diperlukan
// - Untuk simplicity, kita hanya return data yang penting untuk user
// - Response model bisa berbeda dengan domain model sesuai kebutuhan bisnis

// Tag json dengan omitempty:
// - Jika field kosong/nil, field tersebut tidak akan muncul di JSON response
// - Berguna untuk field yang opsional

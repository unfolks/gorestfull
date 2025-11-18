package web

// ProductUpdateRequest adalah model untuk request update product
// Digunakan saat user mengirim PUT request ke /api/products/:id
type ProductUpdateRequest struct {
	Id          int     `validate:"required" json:"id"`                        // ID produk yang akan diupdate (wajib)
	Name        string  `validate:"required,min=3,max=200" json:"name"`        // Nama produk (wajib, 3-200 karakter)
	Price       float64 `validate:"required,gt=0" json:"price"`                // Harga produk (wajib, harus lebih dari 0)
	Quantity    int     `validate:"required,gte=0" json:"quantity"`            // Stok produk (wajib, minimal 0)
	CategoryId  int     `validate:"required" json:"category_id"`               // ID kategori (wajib)
	Description string  `validate:"omitempty,max=1000" json:"description"`     // Deskripsi (opsional, max 1000 karakter)
}

// Perbedaan dengan CreateRequest:
// - Ada field Id karena kita perlu tahu product mana yang akan diupdate
// - Semua field lainnya sama dengan CreateRequest

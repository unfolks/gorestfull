package web

// ProductCreateRequest adalah model untuk request pembuatan product baru
// Digunakan saat user mengirim POST request ke /api/products
type ProductCreateRequest struct {
	Name        string  `validate:"required,min=3,max=200" json:"name"`        // Nama produk (wajib, 3-200 karakter)
	Price       float64 `validate:"required,gt=0" json:"price"`                // Harga produk (wajib, harus lebih dari 0)
	Quantity    int     `validate:"required,gte=0" json:"quantity"`            // Stok produk (wajib, minimal 0)
	CategoryId  int     `validate:"required" json:"category_id"`               // ID kategori (wajib)
	Description string  `validate:"omitempty,max=1000" json:"description"`     // Deskripsi (opsional, max 1000 karakter)
}

// Penjelasan validate tags:
// - required: Field wajib diisi
// - min=3: Minimal 3 karakter
// - max=200: Maksimal 200 karakter
// - gt=0: Greater than 0 (lebih dari 0)
// - gte=0: Greater than or equal 0 (lebih dari sama dengan 0)
// - omitempty: Boleh kosong (opsional)

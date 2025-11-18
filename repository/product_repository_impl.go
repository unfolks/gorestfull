package repository

import (
	"context"
	"database/sql"
	"errors"
	"go-rest-api/helper"
	"go-rest-api/model/domain"
)

// ProductRepositoryImpl adalah implementasi dari interface ProductRepository
// Struct ini berisi logika CRUD sebenarnya yang berinteraksi dengan database
type ProductRepositoryImpl struct {
	// Empty struct - tidak perlu field karena semua operasi menggunakan transaction yang dikirim dari luar
}

// NewProductRepositoryImpl adalah constructor untuk membuat instance ProductRepositoryImpl
// Return: Interface ProductRepository (bukan struct langsung) -> Dependency Injection pattern
func NewProductRepositoryImpl() ProductRepository {
	return &ProductRepositoryImpl{}
}

// Save menyimpan product baru ke database
func (repository *ProductRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product {
	// SQL query untuk insert data
	// RETURNING id -> PostgreSQL feature untuk langsung return ID yang baru dibuat
	SQL := "INSERT INTO product (name, price, quantity, category_id, description) VALUES ($1, $2, $3, $4, $5) RETURNING id"

	var id int
	// QueryRowContext: Execute query dan ambil 1 row hasil
	// Scan: Ambil value dari kolom RETURNING id dan simpan ke variable id
	err := tx.QueryRowContext(ctx, SQL, product.Name, product.Price, product.Quantity, product.CategoryId, product.Description).Scan(&id)
	helper.PanicIfError(err)

	// Set ID yang baru di-generate ke product object
	product.Id = id
	return product
}

// Update mengupdate data product yang sudah ada
func (repository *ProductRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, product domain.Product) domain.Product {
	// SQL query untuk update data
	// $1, $2, dst adalah placeholder untuk parameter (mencegah SQL injection)
	SQL := "UPDATE product SET name = $1, price = $2, quantity = $3, category_id = $4, description = $5, updated_at = CURRENT_TIMESTAMP WHERE id = $6"

	// ExecContext: Execute query yang tidak return data (UPDATE, DELETE, INSERT tanpa RETURNING)
	_, err := tx.ExecContext(ctx, SQL, product.Name, product.Price, product.Quantity, product.CategoryId, product.Description, product.Id)
	helper.PanicIfError(err)

	return product
}

// Delete menghapus product dari database
func (repository *ProductRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, product domain.Product) {
	SQL := "DELETE FROM product WHERE id = $1"
	_, err := tx.ExecContext(ctx, SQL, product.Id)
	helper.PanicIfError(err)
}

// FindById mencari product berdasarkan ID
func (repository *ProductRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, productId int) (domain.Product, error) {
	// Query untuk ambil 1 product berdasarkan ID
	SQL := "SELECT id, name, price, quantity, category_id, description, created_at, updated_at FROM product WHERE id = $1"

	// QueryContext: Execute query yang return multiple rows (walaupun kita expect cuma 1)
	rows, err := tx.QueryContext(ctx, SQL, productId)
	helper.PanicIfError(err)
	defer rows.Close() // PENTING: Tutup rows setelah selesai untuk free up resources

	product := domain.Product{}

	// rows.Next(): Pindah ke row berikutnya, return true jika ada data
	if rows.Next() {
		// Scan: Ambil data dari setiap kolom dan masukkan ke struct
		// Urutan harus sama dengan urutan kolom di SELECT
		err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.Quantity,
			&product.CategoryId, &product.Description, &product.CreatedAt, &product.UpdatedAt)
		helper.PanicIfError(err)
		return product, nil // Berhasil, return product tanpa error
	} else {
		// Tidak ada data ditemukan
		return product, errors.New("product not found")
	}
}

// FindAll mengambil semua product dari database
func (repository *ProductRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) []domain.Product {
	SQL := "SELECT id, name, price, quantity, category_id, description, created_at, updated_at FROM product ORDER BY id ASC"

	rows, err := tx.QueryContext(ctx, SQL)
	helper.PanicIfError(err)
	defer rows.Close()

	// Slice untuk menampung semua product
	var products []domain.Product

	// Loop semua rows yang di-return
	for rows.Next() {
		product := domain.Product{}
		err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.Quantity,
			&product.CategoryId, &product.Description, &product.CreatedAt, &product.UpdatedAt)
		helper.PanicIfError(err)

		// Append product ke slice
		products = append(products, product)
	}

	return products
}

// PENJELASAN PENTING:
//
// 1. Mengapa pakai pointer receiver (*ProductRepositoryImpl)?
//    - Di Go, jika tidak pakai pointer, struct akan di-copy (pass by value)
//    - Dengan pointer, kita modifikasi object yang sama (lebih efisien)
//
// 2. Mengapa pakai $1, $2, dst (prepared statement)?
//    - Mencegah SQL Injection attack
//    - Database driver otomatis escape special characters
//    - Contoh serangan: name = "'; DROP TABLE product; --"
//
// 3. Mengapa pakai Context?
//    - Untuk timeout: context bisa dibatalkan jika query terlalu lama
//    - Untuk cancellation: jika user cancel request, query juga ikut dibatalkan
//
// 4. Mengapa pakai Transaction (*sql.Tx)?
//    - ACID compliance (Atomicity, Consistency, Isolation, Durability)
//    - Jika error di tengah proses, bisa rollback semua perubahan
//
// 5. defer rows.Close()
//    - Memastikan connection ke database di-release setelah selesai
//    - Mencegah connection leak (memory leak)
//    - defer = akan dieksekusi setelah function return

package repository

import (
	"context"
	"database/sql"
	"go-rest-api/model/domain"
)

// membuat kontrak dalam bentuk interface -> nanti implementasinya menggunakan struct
// parameter pertama adalah context
// parameter kedua adalah transaksi / transactional
// parameter ketiga adalah data yang aslinya diambil dari model domain sesuai dengan kebutuhan
type CategoryRepository interface {
	Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category
	Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category
	Delete(ctx context.Context, tx *sql.Tx, category domain.Category)
	FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error)
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Category
}

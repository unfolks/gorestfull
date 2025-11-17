package service

import (
	"context"
	"go-rest-api/model/web"
)

// bisnis logic
// bikin kontraknya
// jangan return kan domainnya karena itu representasi dari tabel
// membuat data model request dan response untuk memfilter data apa yang dibutuhkan
type CategoryService interface {
	Create(ctx context.Context, request web.CategoryCreateRequest) web.CategoryResponse
	Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse
	Delete(ctx context.Context, categoryId int)
	FindById(ctx context.Context, categoryId int) web.CategoryResponse
	FindAll(ctx context.Context) []web.CategoryResponse
}

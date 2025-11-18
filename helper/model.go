package helper

import (
	"go-rest-api/model/domain"
	"go-rest-api/model/web"
)

func ToCategoryResponse(category domain.Category) web.CategoryResponse {
	return web.CategoryResponse{
		Id:   category.Id,
		Name: category.Name,
	}
}

func ToCategoryResponses(categories []domain.Category) []web.CategoryResponse {
	var categoryResponses []web.CategoryResponse
	for _, category := range categories {
		categoryResponses = append(categoryResponses, ToCategoryResponse(category))
	}
	return categoryResponses
}

// ToProductResponse mengkonversi domain.Product ke web.ProductResponse
// Fungsi ini memfilter field mana saja yang akan dikirim ke user
func ToProductResponse(product domain.Product) web.ProductResponse {
	return web.ProductResponse{
		Id:          product.Id,
		Name:        product.Name,
		Price:       product.Price,
		Quantity:    product.Quantity,
		CategoryId:  product.CategoryId,
		Description: product.Description,
		// CreatedAt dan UpdatedAt tidak dikembalikan (bisa ditambahkan jika diperlukan)
	}
}

// ToProductResponses mengkonversi slice domain.Product ke slice web.ProductResponse
// Digunakan untuk FindAll yang return multiple products
func ToProductResponses(products []domain.Product) []web.ProductResponse {
	var productResponses []web.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, ToProductResponse(product))
	}
	return productResponses
}

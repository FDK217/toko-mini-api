package service

import (
	"context"

	"toko-mini/internal/model"
)

// ProductStore adalah kontrak akses data yang dibutuhkan ProductService.
type ProductStore interface {
	List(ctx context.Context) ([]model.Product, error)
}

// ProductService berisi aturan bisnis untuk produk.
type ProductService struct {
	products ProductStore
}

func NewProductService(products ProductStore) *ProductService {
	return &ProductService{products: products}
}

// ListProducts mengembalikan seluruh produk untuk endpoint GET /products.
func (s *ProductService) ListProducts(ctx context.Context) ([]model.Product, error) {
	products, err := s.products.List(ctx)
	if err != nil {
		return nil, err
	}
	return products, nil
}

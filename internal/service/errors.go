package service

import "errors"

// Sentinel error yang mewakili kesalahan bisnis yang bisa dipetakan ke HTTP.
var (
	ErrInvalidInput    = errors.New("permintaan tidak valid")
	ErrProductNotFound = errors.New("produk tidak ditemukan")
	ErrOrderNotFound   = errors.New("pesanan tidak ditemukan")
	ErrOutOfStock      = errors.New("stok produk tidak mencukupi")
)

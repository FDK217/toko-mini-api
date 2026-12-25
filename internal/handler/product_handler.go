package handler

import (
	"log"
	"net/http"

	"toko-mini/internal/service"
)

// ProductHandler menangani endpoint yang berhubungan dengan produk.
type ProductHandler struct {
	products *service.ProductService
}

func NewProductHandler(products *service.ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

// List menangani GET /products.
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.products.ListProducts(r.Context())
	if err != nil {
		log.Printf("GET /products: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server")
		return
	}

	writeJSON(w, http.StatusOK, successResponse{Data: products})
}

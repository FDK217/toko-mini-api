package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"toko-mini/internal/model"
	"toko-mini/internal/service"
)

const maxBodyBytes = 1 << 20 // 1 MB

// OrderHandler menangani endpoint pemesanan.
type OrderHandler struct {
	orders *service.OrderService
}

func NewOrderHandler(orders *service.OrderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

// Create menangani POST /orders.
func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	req, message := decodeCreateOrder(w, r)
	if message != "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", message)
		return
	}

	order, err := h.orders.CreateOrder(r.Context(), req.ProductID, req.Quantity)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Permintaan tidak valid")
		case errors.Is(err, service.ErrProductNotFound):
			writeError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk tidak ditemukan")
		case errors.Is(err, service.ErrOutOfStock):
			writeError(w, http.StatusConflict, "OUT_OF_STOCK", "Stok produk tidak mencukupi")
		default:
			log.Printf("POST /orders: %v", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server")
		}
		return
	}

	writeJSON(w, http.StatusCreated, successResponse{Data: order})
}

// GetByID menangani GET /orders/{id}.
func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "id harus bilangan bulat positif")
		return
	}

	order, err := h.orders.GetOrderByID(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "id harus bilangan bulat positif")
		case errors.Is(err, service.ErrOrderNotFound):
			writeError(w, http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan")
		default:
			log.Printf("GET /orders/%d: %v", id, err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server")
		}
		return
	}

	writeJSON(w, http.StatusOK, successResponse{Data: order})
}

// decodeCreateOrder membaca body JSON secara ketat lalu memvalidasi nilainya.
// Nama field dicocokkan persis (peka huruf besar/kecil), field tak dikenal
// ditolak, field ganda ditolak, dan hanya satu objek JSON yang diperbolehkan.
// Jika valid, string message yang dikembalikan kosong.
func decodeCreateOrder(w http.ResponseWriter, r *http.Request) (model.CreateOrderRequest, string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)

	// Body wajib berupa objek JSON.
	tok, err := dec.Token()
	if err != nil {
		return model.CreateOrderRequest{}, "Body permintaan harus berupa JSON yang valid"
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return model.CreateOrderRequest{}, "Body permintaan harus berupa objek JSON"
	}

	// Kumpulkan field dengan nama persis; field tak dikenal atau ganda ditolak.
	fields := make(map[string]json.RawMessage, 2)
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return model.CreateOrderRequest{}, "Body permintaan harus berupa JSON yang valid"
		}
		key, ok := keyToken.(string)
		if !ok {
			return model.CreateOrderRequest{}, "Body permintaan harus berupa JSON yang valid"
		}
		if key != "product_id" && key != "quantity" {
			return model.CreateOrderRequest{}, "Field tidak dikenal: " + key
		}
		if _, exists := fields[key]; exists {
			return model.CreateOrderRequest{}, "Field duplikat: " + key
		}

		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return model.CreateOrderRequest{}, "Body permintaan harus berupa JSON yang valid"
		}
		fields[key] = raw
	}

	// Tutup objek JSON.
	if _, err := dec.Token(); err != nil {
		return model.CreateOrderRequest{}, "Body permintaan harus berupa JSON yang valid"
	}

	// Pastikan tidak ada data tambahan setelah objek JSON pertama.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return model.CreateOrderRequest{}, "Body hanya boleh berisi satu objek JSON"
	}

	var req model.CreateOrderRequest
	if raw, ok := fields["product_id"]; ok {
		if err := json.Unmarshal(raw, &req.ProductID); err != nil {
			return model.CreateOrderRequest{}, "product_id harus bilangan bulat minimal 1"
		}
	}
	if raw, ok := fields["quantity"]; ok {
		if err := json.Unmarshal(raw, &req.Quantity); err != nil {
			return model.CreateOrderRequest{}, "quantity harus bilangan bulat antara 1 dan 1000000"
		}
	}

	if req.ProductID < 1 {
		return model.CreateOrderRequest{}, "product_id harus bilangan bulat minimal 1"
	}
	if req.Quantity < 1 || req.Quantity > service.MaxOrderQuantity {
		return model.CreateOrderRequest{}, "quantity harus bilangan bulat antara 1 dan 1000000"
	}

	return req, ""
}

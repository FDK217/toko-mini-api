package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"toko-mini/internal/model"
)

const MaxOrderQuantity = 1_000_000

// ProductStoreForOrder adalah kontrak repository produk yang dibutuhkan OrderService.
type ProductStoreForOrder interface {
	DecreaseStock(ctx context.Context, tx *sql.Tx, productID int64, quantity int) (model.Product, error)
	Exists(ctx context.Context, tx *sql.Tx, productID int64) (bool, error)
}

// OrderStore adalah kontrak repository pesanan yang dibutuhkan OrderService.
type OrderStore interface {
	Create(ctx context.Context, tx *sql.Tx, order model.Order) (model.Order, error)
	FindByID(ctx context.Context, id int64) (model.Order, error)
}

// OrderService berisi aturan bisnis pemesanan dan mengatur batas transaksi.
type OrderService struct {
	db       *sql.DB
	products ProductStoreForOrder
	orders   OrderStore
}

func NewOrderService(db *sql.DB, products ProductStoreForOrder, orders OrderStore) *OrderService {
	return &OrderService{db: db, products: products, orders: orders}
}

// CreateOrder membuat pesanan dan mengurangi stok dalam satu transaksi.
//
// Aturan inti:
//   - Stok dikurangi dengan UPDATE bersyarat (atomik) di repository.
//   - Jika tidak ada baris yang ter-update: produk tidak ada -> ErrProductNotFound,
//     produk ada tetapi stok kurang -> ErrOutOfStock.
//   - Pengurangan stok dan pencatatan order di-commit bersama; jika salah satu
//     gagal, seluruh transaksi di-rollback.
func (s *OrderService) CreateOrder(ctx context.Context, productID int64, quantity int) (model.Order, error) {
	if productID < 1 || quantity < 1 || quantity > MaxOrderQuantity {
		return model.Order{}, ErrInvalidInput
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Order{}, fmt.Errorf("begin transaction: %w", err)
	}
	// Rollback aman dipanggil setelah commit (no-op); berfungsi saat ada error sebelum commit.
	defer tx.Rollback()

	product, err := s.products.DecreaseStock(ctx, tx, productID, quantity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			exists, checkErr := s.products.Exists(ctx, tx, productID)
			if checkErr != nil {
				return model.Order{}, fmt.Errorf("check product: %w", checkErr)
			}
			if !exists {
				return model.Order{}, ErrProductNotFound
			}
			return model.Order{}, ErrOutOfStock
		}
		return model.Order{}, fmt.Errorf("decrease stock: %w", err)
	}

	order := model.Order{
		ProductID:  productID,
		Quantity:   quantity,
		UnitPrice:  product.Price,
		TotalPrice: product.Price * int64(quantity),
	}

	created, err := s.orders.Create(ctx, tx, order)
	if err != nil {
		return model.Order{}, fmt.Errorf("create order: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, fmt.Errorf("commit transaction: %w", err)
	}
	return created, nil
}

// GetOrderByID mengambil detail pesanan untuk endpoint GET /orders/{id}.
func (s *OrderService) GetOrderByID(ctx context.Context, id int64) (model.Order, error) {
	if id < 1 {
		return model.Order{}, ErrInvalidInput
	}

	order, err := s.orders.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Order{}, ErrOrderNotFound
		}
		return model.Order{}, fmt.Errorf("find order: %w", err)
	}
	return order, nil
}

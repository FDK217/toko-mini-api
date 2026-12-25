package repository

import (
	"context"
	"database/sql"
	"fmt"

	"toko-mini/internal/model"
)

// OrderRepository menangani seluruh akses database untuk tabel orders.
type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create menyimpan satu pesanan di dalam transaksi yang sedang berjalan.
func (r *OrderRepository) Create(ctx context.Context, tx *sql.Tx, order model.Order) (model.Order, error) {
	const query = `
		INSERT INTO orders (product_id, quantity, unit_price, total_price)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`

	err := tx.QueryRowContext(ctx, query,
		order.ProductID, order.Quantity, order.UnitPrice, order.TotalPrice,
	).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return model.Order{}, fmt.Errorf("insert order: %w", err)
	}
	order.CreatedAt = order.CreatedAt.UTC()
	return order, nil
}

// FindByID mengambil satu pesanan berdasarkan id.
// Jika tidak ditemukan, error sql.ErrNoRows dikembalikan apa adanya.
func (r *OrderRepository) FindByID(ctx context.Context, id int64) (model.Order, error) {
	const query = `
		SELECT id, product_id, quantity, unit_price, total_price, created_at
		FROM orders
		WHERE id = $1`

	var o model.Order
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.ProductID, &o.Quantity, &o.UnitPrice, &o.TotalPrice, &o.CreatedAt,
	)
	if err != nil {
		return model.Order{}, err
	}
	o.CreatedAt = o.CreatedAt.UTC()
	return o, nil
}

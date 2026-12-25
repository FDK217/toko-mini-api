package repository

import (
	"context"
	"database/sql"
	"fmt"

	"toko-mini/internal/model"
)

// ProductRepository menangani seluruh akses database untuk tabel products.
type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// List mengambil seluruh produk diurutkan berdasarkan id.
func (r *ProductRepository) List(ctx context.Context) ([]model.Product, error) {
	const query = `SELECT id, name, price, stock FROM products ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	// Slice dibuat non-nil agar tabel kosong menghasilkan JSON [] bukan null.
	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}

// DecreaseStock mengurangi stok hanya bila stok mencukupi.
//
// Query UPDATE ini adalah kunci keamanan konkurensi: PostgreSQL mengunci baris
// produk yang di-update sampai transaksi selesai, lalu transaksi lain yang
// menunggu akan mengevaluasi ulang kondisi "stock >= $1" terhadap nilai stok
// terbaru. Jika stok tidak cukup, tidak ada baris yang dikembalikan dan
// error yang dikembalikan adalah sql.ErrNoRows.
func (r *ProductRepository) DecreaseStock(ctx context.Context, tx *sql.Tx, productID int64, quantity int) (model.Product, error) {
	const query = `
		UPDATE products
		SET stock = stock - $1
		WHERE id = $2 AND stock >= $1
		RETURNING id, name, price, stock`

	var p model.Product
	err := tx.QueryRowContext(ctx, query, quantity, productID).
		Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
	if err != nil {
		// sql.ErrNoRows diteruskan apa adanya untuk dibedakan service menjadi 404 atau 409.
		return model.Product{}, err
	}
	return p, nil
}

// Exists memeriksa apakah produk dengan id tertentu ada di database.
func (r *ProductRepository) Exists(ctx context.Context, tx *sql.Tx, productID int64) (bool, error) {
	const query = `SELECT 1 FROM products WHERE id = $1`

	var one int
	err := tx.QueryRowContext(ctx, query, productID).Scan(&one)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("check product exists: %w", err)
	}
	return true, nil
}

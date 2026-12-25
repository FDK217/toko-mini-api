package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"toko-mini/internal/handler"
	"toko-mini/internal/repository"
	"toko-mini/internal/service"
)

const (
	// Port host 5433 dipakai agar tidak bentrok dengan PostgreSQL yang mungkin sudah terpasang di host.
	defaultDatabaseURL = "postgres://toko:toko@localhost:5433/toko_mini?sslmode=disable"
	defaultPort        = "8080"
)

func main() {
	databaseURL := getenv("DATABASE_URL", defaultDatabaseURL)
	port := getenv("PORT", defaultPort)

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("gagal membuka koneksi database: %v", err)
	}
	defer db.Close()

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		log.Fatalf("database tidak dapat dihubungi: %v", err)
	}

	// Wiring: repository -> service -> handler.
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	productService := service.NewProductService(productRepo)
	orderService := service.NewOrderService(db, productRepo, orderRepo)

	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", productHandler.List)
	mux.HandleFunc("POST /orders", orderHandler.Create)
	mux.HandleFunc("GET /orders/{id}", orderHandler.GetByID)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Toko Mini API berjalan di http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server berhenti: %v", err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

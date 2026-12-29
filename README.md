# Toko Mini API

REST API sederhana berbahasa **Go** dengan database **PostgreSQL** untuk mengelola produk dan pesanan. Proyek ini dibuat untuk tugas remidi Pengembangan Backend Dasar.

Aturan inti:

> **Pesanan mengurangi stok produk. Pesanan yang melebihi stok ditolak (409).**

Aturan tersebut tetap terjaga ketika dua permintaan datang bersamaan: pengurangan stok dilakukan dengan `UPDATE` bersyarat yang atomik di dalam transaksi database.

![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1) ![Docker](https://img.shields.io/badge/Docker%20Compose-v2-2496ED)

---

## Fitur

| Method | Endpoint | Fungsi |
| :--- | :--- | :--- |
| `GET` | `/products` | Melihat daftar produk beserta stoknya |
| `POST` | `/orders` | Membuat pesanan dan mengurangi stok produk |
| `GET` | `/orders/{id}` | Melihat detail pesanan berdasarkan ID |

Tidak ada login, frontend, maupun deploy — sesuai ruang lingkup tugas.

---

## Teknologi

- **Go** 1.23+ (router `net/http` bawaan, tanpa framework)
- **PostgreSQL 16** (dijalankan lewat Docker Compose)
- **pgx/v5** (`database/sql` driver untuk PostgreSQL)
- **curl / Postman** untuk pengujian manual

---

## Struktur Proyek

```
toko-mini/
├── cmd/api/main.go                  # entry point, wiring dependency, routing
├── internal/
│   ├── model/                       # struct Product, Order, CreateOrderRequest
│   ├── repository/                  # akses database (SQL)
│   ├── service/                     # aturan bisnis, batas transaksi, sentinel error
│   └── handler/                     # parsing HTTP, validasi format, mapping error -> status
├── migrations/
│   ├── 001_init.sql                 # tabel products & orders + constraint
│   └── 002_seed.sql                 # data awal untuk demo
├── scripts/
│   └── concurrency-check/main.go    # utilitas uji permintaan bersamaan (opsional untuk demo)
├── docker-compose.yml               # PostgreSQL 16 + auto-migrasi dari folder migrations
├── .env.example
├── go.mod / go.sum
└── README.md
```

Alur permintaan:

```
HTTP Request -> Handler -> Service -> Repository -> PostgreSQL
```

- **Handler** hanya mengurus HTTP: decode JSON ketat, validasi format, memanggil service, memetakan error ke status HTTP.
- **Service** memegang aturan bisnis dan batas transaksi (`BeginTx`, `Commit`, `Rollback`).
- **Repository** hanya berisi query SQL; tidak tahu status HTTP.

---

## Prasyarat

- [Go](https://go.dev/dl/) 1.23 atau lebih baru
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (dengan Docker Compose v2)
- `curl` atau Postman

---

## Cara Menjalankan

Semua perintah dijalankan dari folder root proyek (`toko-mini/`).

### 1. Jalankan PostgreSQL

```powershell
docker compose up -d
```

Saat volume database pertama kali dibuat, PostgreSQL otomatis menjalankan `migrations/001_init.sql` dan `migrations/002_seed.sql`, sehingga tabel dan 3 produk awal langsung tersedia. Tunggu beberapa detik sampai container sehat (bisa dicek dengan `docker compose ps`).

### 2. Unduh dependensi Go

```powershell
go mod download
```

### 3. Jalankan API

```powershell
go run ./cmd/api
```

Server berjalan di `http://localhost:8080` dan siap menerima permintaan. Hentikan dengan `Ctrl+C`.

Secara default aplikasi memakai:

| Variabel | Default |
| :--- | :--- |
| `DATABASE_URL` | `postgres://toko:toko@localhost:5433/toko_mini?sslmode=disable` |
| `PORT` | `8080` |

Jika ingin mengubah, salin `.env.example` menjadi `.env` lalu set variabel environment di terminal, misalnya:

```powershell
$env:PORT = "9090"
$env:DATABASE_URL = "postgres://toko:toko@localhost:5433/toko_mini?sslmode=disable"
go run ./cmd/api
```

> Aplikasi membaca environment langsung dengan `os.Getenv`, jadi file `.env` tidak dibaca otomatis.

> **Catatan port:** PostgreSQL di Docker Compose dipetakan ke port host **5433** (`5433:5432`) agar tidak bentrok dengan PostgreSQL yang mungkin sudah terpasang di komputer pada port 5432. Jika port 5433 juga terpakai, ubah pemetaan port di `docker-compose.yml` dan sesuaikan `DATABASE_URL`.

### 4. Reset data untuk demo ulang

```powershell
docker compose down -v
docker compose up -d
```

Perintah `down -v` menghapus volume database sehingga migrasi dan seed dijalankan ulang dari awal (stok Kopi Susu kembali 10).

---

## Daftar Produk Awal (Seed)

| id | name | price | stock |
| :--- | :--- | ---: | ---: |
| 1 | Kopi Susu | 18000 | 10 |
| 2 | Roti Bakar | 12000 | 5 |
| 3 | Teh Botol | 5000 | 0 |

---

## Dokumentasi Endpoint

Base URL: `http://localhost:8080`

- Semua respons sukses dibungkus `{"data": ...}`.
- Semua respons error dibungkus `{"error": {"code": "...", "message": "..."}}`.
- Uang selalu bilangan bulat rupiah. Waktu berformat RFC 3339 UTC.

### Kode Error

| HTTP | `error.code` | Kapan muncul |
| :--- | :--- | :--- |
| 400 | `INVALID_REQUEST` | JSON rusak, tipe/nilai field salah, field tak dikenal, `id` path tidak valid |
| 404 | `PRODUCT_NOT_FOUND` | `product_id` pada `POST /orders` tidak ada |
| 404 | `ORDER_NOT_FOUND` | `id` pada `GET /orders/{id}` tidak ada |
| 409 | `OUT_OF_STOCK` | Stok produk kurang dari `quantity` |
| 500 | `INTERNAL_ERROR` | Gangguan database / error tak terduga |

### 1. `GET /products`

Mengembalikan seluruh produk, diurutkan berdasarkan `id`.

```powershell
curl.exe -i http://localhost:8080/products
```

Respons `200 OK`:

```json
{
  "data": [
    { "id": 1, "name": "Kopi Susu", "price": 18000, "stock": 10 },
    { "id": 2, "name": "Roti Bakar", "price": 12000, "stock": 5 },
    { "id": 3, "name": "Teh Botol", "price": 5000, "stock": 0 }
  ]
}
```

### 2. `POST /orders`

Body JSON:

| Field | Tipe | Wajib | Aturan |
| :--- | :--- | :--- | :--- |
| `product_id` | integer | Ya | ≥ 1 |
| `quantity` | integer | Ya | 1 s.d. 1.000.000 |

Field tak dikenal ditolak (`400 INVALID_REQUEST`). Nama field dicocokkan persis/peka huruf besar-kecil (`product_id`, `quantity`), field duplikat ditolak, dan body hanya boleh berisi satu objek JSON.

```powershell
curl.exe -i -X POST http://localhost:8080/orders `
  -H "Content-Type: application/json" `
  --data-binary '{\"product_id\":1,\"quantity\":2}'
```

Respons `201 Created`:

```json
{
  "data": {
    "id": 1,
    "product_id": 1,
    "quantity": 2,
    "unit_price": 18000,
    "total_price": 36000,
    "created_at": "2026-12-29T10:15:30.123456Z"
  }
}
```

Setelah itu stok Kopi Susu menjadi 8.

Kemungkinan hasil lain:

| Permintaan | Status | `error.code` |
| :--- | :--- | :--- |
| `{"product_id":1,"quantity":2}` | 201 | — (stok 10 → 8) |
| `{"product_id":999,"quantity":1}` | 404 | `PRODUCT_NOT_FOUND` |
| `{"product_id":1,"quantity":999}` | 409 | `OUT_OF_STOCK` |
| `{"product_id":3,"quantity":1}` (stok 0) | 409 | `OUT_OF_STOCK` |
| `{"product_id":1,"quantity":0}` | 400 | `INVALID_REQUEST` |
| `{"product_id":1,"quantity":"dua"}` | 400 | `INVALID_REQUEST` |
| `{"product_id":1,"quantity":1,"foo":true}` | 400 | `INVALID_REQUEST` |

### 3. `GET /orders/{id}`

```powershell
curl.exe -i http://localhost:8080/orders/1
```

- `200 OK` bila ditemukan, bentuk data sama dengan respons `POST /orders`.
- `400 INVALID_REQUEST` bila `id` bukan bilangan bulat positif (mis. `/orders/abc`, `/orders/0`).
- `404 ORDER_NOT_FOUND` bila pesanan tidak ada (mis. `/orders/999`).

---

> **Catatan kutip untuk PowerShell 5.1 (Windows PowerShell):** tanda kutip di dalam JSON perlu di-escape dengan backslash seperti contoh `--data-binary '{\"product_id\":1,\"quantity\":2}'` (sudah diuji). Jika memakai PowerShell 7, Git Bash, macOS, atau Linux, hilangkan backslash-nya: `--data-binary '{"product_id":1,"quantity":2}'`.

## Contoh Pengujian Lengkap (201, 404, 409)

Jalankan setelah database & API berjalan:

```powershell
# 1. Lihat produk (200)
curl.exe -i http://localhost:8080/products

# 2. Buat pesanan sukses -> 201, stok 10 menjadi 8
curl.exe -i -X POST http://localhost:8080/orders `
  -H "Content-Type: application/json" `
  --data-binary '{\"product_id\":1,\"quantity\":2}'

# 3. Lihat pesanan -> 200
curl.exe -i http://localhost:8080/orders/1

# 4. Produk tidak ditemukan -> 404
curl.exe -i -X POST http://localhost:8080/orders `
  -H "Content-Type: application/json" `
  --data-binary '{\"product_id\":999,\"quantity\":1}'

# 5. Stok tidak cukup -> 409
curl.exe -i -X POST http://localhost:8080/orders `
  -H "Content-Type: application/json" `
  --data-binary '{\"product_id\":1,\"quantity\":999}'

# 6. Pesanan tidak ditemukan -> 404
curl.exe -i http://localhost:8080/orders/999

# 7. Validasi input -> 400
curl.exe -i -X POST http://localhost:8080/orders `
  -H "Content-Type: application/json" `
  --data-binary '{\"product_id\":1,\"quantity\":0}'

# 8. Lihat isi database
docker compose exec db psql -U toko -d toko_mini -c "SELECT id, name, price, stock FROM products ORDER BY id;"
docker compose exec db psql -U toko -d toko_mini -c "SELECT id, product_id, quantity, unit_price, total_price FROM orders ORDER BY id;"
```

Di Git Bash / macOS / Linux, ganti `curl.exe` menjadi `curl` dan sesuaikan tanda sambung baris (`\`).

---

## Bagaimana Aturan Stok Dijaga Saat Permintaan Bersamaan

### Masalah

Pola naif `SELECT stock` → cek di Go → `UPDATE products SET stock = sisa` rentan **lost update**. Dua permintaan yang sama-sama membaca stok 10 bisa sama-sama mengira stok cukup, lalu sama-sama berhasil — padahal stok hanya cukup untuk satu.

### Solusi di Kode

Semua terjadi dalam **satu transaksi** (`OrderService.CreateOrder`):

```sql
-- 1. Kurangi stok hanya jika cukup; atomik dalam satu pernyataan
UPDATE products
SET stock = stock - $1
WHERE id = $2 AND stock >= $1
RETURNING id, name, price, stock;

-- 2. Jika 0 baris terkena: cek apakah produk ada
SELECT 1 FROM products WHERE id = $1;
--    tidak ada  -> ROLLBACK, 404 PRODUCT_NOT_FOUND
--    ada        -> ROLLBACK, 409 OUT_OF_STOCK

-- 3. Jika stok berhasil dikurangi, simpan pesanan (masih di transaksi yang sama)
INSERT INTO orders (product_id, quantity, unit_price, total_price)
VALUES ($1, $2, $3, $4)
RETURNING id, created_at;

-- 4. COMMIT (stok berkurang + order tersimpan bersama)
```

Mengapa aman:

1. **Row-level lock**: `UPDATE` mengunci baris produk sampai transaksi selesai. Transaksi kedua yang menyentuh baris sama akan **menunggu**.
2. **Evaluasi ulang kondisi**: setelah transaksi pertama commit, PostgreSQL mengevaluasi ulang `WHERE stock >= $1` terhadap stok terbaru (`READ COMMITTED`). Jika stok sudah tidak cukup, 0 baris terkena → service membalas `409`.
3. **Satu pernyataan SQL** untuk cek sekaligus kurangi → tidak ada celah antara membaca dan menulis.
4. **Transaksi** → pengurangan stok dan insert order selalu sukses/gagal bersama. Jika insert gagal, `defer tx.Rollback()` mengembalikan stok.
5. **Lapisan terakhir**: `CHECK (stock >= 0)` pada tabel `products` membuat database menolak stok negatif sekalipun ada bug di kode.

Skenario dua permintaan bersamaan (stok 10, masing-masing minta 7):

| Waktu | Transaksi A | Transaksi B | Stok | Order |
| :--- | :--- | :--- | :---: | :---: |
| t1 | `UPDATE ... WHERE stock >= 7` → mengunci baris, stok 10→3 | menunggu lock | 3 (belum commit) | — |
| t2 | `INSERT orders`, `COMMIT` → **201** | menunggu | 3 | 1 |
| t3 | — | evaluasi ulang `3 >= 7` → 0 baris → produk ada → `ROLLBACK` → **409** | 3 | 1 |

Hasil akhir: tepat satu `201`, satu `409`, stok akhir 3, satu order. Tidak ada overselling.

### Menguji Konkurensi

Reset data agar stok Kopi Susu kembali 10:

```powershell
docker compose down -v
docker compose up -d
```

Kirim dua permintaan `POST /orders` (masing-masing qty 7) secara benar-benar bersamaan memakai utilitas Go di repo (semua request menunggu satu gerbang yang sama):

```powershell
go run ./scripts/concurrency-check -n 2 -product 1 -qty 7
```

Ekspektasi output: satu respons `HTTP 201`, satu `HTTP 409 OUT_OF_STOCK`, dan ringkasan:

```
201: 1
409: 1
```

Alternatif tanpa utilitas (dua job PowerShell paralel):

```powershell
$body = '{"product_id":1,"quantity":7}'
1..2 | ForEach-Object {
  $n = $_
  Start-Job -ScriptBlock {
    param($n, $body)
    $out = & curl.exe -s -w "`nHTTP_STATUS:%{http_code}" -X POST http://localhost:8080/orders `
      -H "Content-Type: application/json" -d $body
    "Job ${n}: $out"
  } -ArgumentList $n, $body
} | Wait-Job | Receive-Job
```

Verifikasi database:

```powershell
docker compose exec db psql -U toko -d toko_mini -c "SELECT id, name, stock FROM products ORDER BY id;"
docker compose exec db psql -U toko -d toko_mini -c "SELECT id, product_id, quantity, total_price FROM orders ORDER BY id;"
```

Ekspektasi: stok Kopi Susu = **3** (10 − 7), hanya **1** baris di `orders`.

Untuk uji yang lebih ramai (10 permintaan qty 1 bersamaan dengan stok 5):

```powershell
docker compose exec db psql -U toko -d toko_mini -c "UPDATE products SET stock = 5 WHERE id = 2;"
go run ./scripts/concurrency-check -n 10 -product 2 -qty 1
```

Ekspektasi ringkasan: `201: 5` dan `409: 5`; stok Roti Bakar menjadi 0 dan hanya ada 5 order untuk produk 2.

---

## Skema Database

```sql
CREATE TABLE products (
    id    BIGSERIAL PRIMARY KEY,
    name  TEXT   NOT NULL,
    price BIGINT NOT NULL CHECK (price >= 0),
    stock INTEGER NOT NULL CHECK (stock >= 0)
);

CREATE TABLE orders (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT  NOT NULL REFERENCES products(id),
    quantity    INTEGER NOT NULL CHECK (quantity > 0),
    unit_price  BIGINT  NOT NULL CHECK (unit_price >= 0),
    total_price BIGINT  NOT NULL CHECK (total_price >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_orders_product_id ON orders (product_id);
```

---

## Catatan Pengembangan

- Tidak ada `restock`/pembatalan pesanan lewat API; produk diisi lewat seed SQL.
- Harga satuan (`unit_price`) disimpan sebagai snapshot saat pesanan dibuat.
- `total_price = unit_price × quantity`.
- Semua query memakai `context.Context` dari request.

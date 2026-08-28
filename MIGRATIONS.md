# Migrasi database microservice

Setiap service yang memiliki koneksi database menyediakan command terpisah di
`cmd/migrate`. Migrasi menggunakan model GORM yang dimiliki service tersebut.
Untuk `berita-service`, command membuat index MongoDB yang dibutuhkan aplikasi.

## Menjalankan seluruh migrasi dengan Docker

Dari direktori `Microservice`:

```sh
./scripts/migrate-all.sh production
```

Argumen environment bersifat opsional dan nilai default-nya `production`.
Nilai yang diterima adalah `development`, `production`, dan `test`.

Runner akan:

1. Menyalakan PostgreSQL dan MongoDB serta menunggu keduanya sehat.
2. Membangun image seluruh service yang mempunyai command migrasi.
3. Menjalankan migrasi secara berurutan: auth, gudang, produk, stok, cart,
   order, notification, berita, lalu statistik.

## Menjalankan satu migrasi dengan Docker

```sh
docker compose up -d --wait postgres mongo
docker compose build produk-service
docker compose run --rm --no-deps produk-service ./migrate -env production
```

Ganti `produk-service` dengan service yang ingin dimigrasikan.

## Menjalankan langsung dari source

Jalankan dari direktori service agar file `.env.<environment>` dapat ditemukan:

```sh
cd produk-service
go run ./cmd/migrate -env development
```

## Catatan kepemilikan schema

- `api-gateway` tidak mempunyai command migrasi karena tidak memiliki database.
- `statistik-service` membaca tabel lintas domain dan tidak memiliki tabel
  sendiri. Command migrasinya tetap tersedia untuk memvalidasi konfigurasi dan
  koneksi PostgreSQL.
- Command aman dijalankan berulang karena menggunakan `AutoMigrate` GORM dan
  pembuatan index MongoDB yang idempoten. Command ini tidak menyediakan rollback
  atau migrasi data historis; perubahan schema destruktif harus dibuat sebagai
  migrasi versi khusus sebelum dipakai di production.

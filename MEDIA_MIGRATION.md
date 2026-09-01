# Migrasi Media ke MinIO

Jalankan MinIO dan database terlebih dahulu. Selalu mulai dengan `dry-run` dari direktori
service terkait. Perintah hanya memigrasikan file yang URL lamanya masih direferensikan
database, sehingga aman dijalankan ulang.

## Produk (PostgreSQL)

```bash
cd produk-service
go run ./cmd/migrate-media -env production -dir uploads/produk -dry-run
go run ./cmd/migrate-media -env production -dir uploads/produk
```

## Berita (MongoDB)

```bash
cd berita-service
go run ./cmd/migrate-media -env production -dir uploads/berita -dry-run
go run ./cmd/migrate-media -env production -dir uploads/berita
```

Pastikan `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, dan
konfigurasi database mengarah ke environment yang benar. Jangan menjalankan mode aktual
sebelum output `dry-run` diperiksa. Setiap proses menghasilkan ringkasan `migrated`,
`skipped`, dan `failed`; exit code non-zero menandakan ada kegagalan.

File lokal lama tidak langsung dihapus. Hapus hanya setelah URL `/storage/...` telah
diverifikasi dapat dibuka melalui API Gateway dan backup tersedia.

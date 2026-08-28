# Pengujian Lokal QMAS Microservices

## Prinsip eksperimen

HTTP REST dan gRPC harus menjalankan use case, payload, data awal, jumlah virtual user,
durasi, timeout, serta resource container yang sama. Satu-satunya variabel yang diubah
adalah `COMM_PROTOCOL=http` atau `COMM_PROTOCOL=grpc` pada service yang diuji.

Jangan membandingkan request browser ke gateway dengan request gRPC langsung. Ukur endpoint
bisnis yang sama melalui API Gateway; komunikasi internal service-lah yang berubah protokol.

## Menjalankan stack

1. Salin nilai development yang aman ke setiap `.env.production` atau gunakan env override.
2. Jalankan `docker compose up --build -d`.
3. Pastikan `curl http://localhost:8000/health` menghasilkan status `ok`.
4. Seed database yang sama sebelum tiap kelompok pengujian.
5. Jalankan smoke test login, produk, cart, checkout/order, dan stok melalui port `8000`.

Service bisnis hanya tersedia pada network Docker. Port host yang dibuka hanya PostgreSQL,
MongoDB, Redis, dan API Gateway. Untuk production, port database juga harus ditutup.

## Matriks pengujian

Jalankan minimal skenario berikut untuk masing-masing protokol:

| Skenario | Pemeriksaan |
|---|---|
| Ambil produk | status, schema respons, produk yang sama |
| Tambah cart | harga tervalidasi, quantity positif, user isolation |
| Buat order | total sama, stok berkurang tepat sekali |
| Stok tidak cukup | order gagal dan tidak ada stok negatif |
| Produk diarsipkan | tidak dapat masuk cart/order baru |
| Riwayat order | nama, SKU, dan harga snapshot tetap tampil |
| Service dependency mati | error terkontrol, tidak menghasilkan order sukses palsu |
| Retry request order | nomor faktur sama dan stok hanya berkurang sekali |
| Item kedua gagal | stok item pertama dikompensasi kembali |
| Kompensasi gagal | status `COMPENSATION_REQUIRED` untuk rekonsiliasi |

## Urutan benchmark

1. Reset database ke snapshot seed.
2. Set seluruh `COMM_PROTOCOL=http`, rebuild/restart service terkait, lalu warm-up.
3. Jalankan beban dan simpan latency p50/p95/p99, throughput, serta error rate.
4. Reset database ke snapshot seed yang sama.
5. Set seluruh `COMM_PROTOCOL=grpc`, restart, warm-up, dan jalankan beban identik.
6. Ulangi beberapa ronde dengan urutan protokol bergantian untuk mengurangi bias cache.

Catat versi image, spesifikasi mesin, jumlah CPU/memori container, waktu pengujian, ukuran
dataset, connection-pool, dan konfigurasi timeout. Gunakan ID unik per iterasi agar retry
tidak tercampur dengan transaksi sebelumnya.

Frontend mengirim `Idempotency-Key` dan mempertahankannya bila terjadi network error atau
timeout. Stok-service mencatat operation key untuk setiap item dan compensating action.
Status `COMPENSATION_REQUIRED` harus direkonsiliasi sebelum pengujian berikutnya.

## Kebijakan lifecycle produk

`DELETE /api/produk/:id` adalah archive/soft delete, bukan physical delete. Produk terarsip:

- tidak dikembalikan oleh lookup produk normal sehingga tidak dapat ditambahkan ke cart/order;
- tidak menghapus baris stok atau histori mutasi;
- tidak menghapus order lama;
- order item menyimpan snapshot `nama_produk`, `kode_sku`, dan `harga`.

Cart yang sudah berisi produk terarsip harus ditandai unavailable oleh proses validasi sebelum
checkout dan dibuang oleh pengguna. Physical purge hanya boleh dilakukan oleh maintenance job
terpisah setelah retention period dan pemeriksaan seluruh referensi historis.

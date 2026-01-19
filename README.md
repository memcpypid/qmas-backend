# QMAS Backend Microservices

Backend QMAS merupakan sistem **E-Commerce berbasis arsitektur Microservices** yang dirancang untuk mendukung penelitian skripsi berjudul:

> **Analisis dan Implementasi Perbandingan Performa Antar-Service pada Arsitektur Microservices Menggunakan gRPC, RESTful API, dan Message Broker (RabbitMQ)**  
> *(Studi Kasus: Aplikasi E-Commerce QMAS M)*

Sistem ini dikembangkan menggunakan **Golang**, **Gin Framework**, **gRPC**, **RabbitMQ**, serta **PostgreSQL dan MongoDB**, dan dideploy menggunakan **Kubernetes**.

---

## 🎯 Tujuan Pengembangan
- Mengimplementasikan arsitektur **Microservices** pada sistem e-commerce
- Membandingkan performa komunikasi antar-service menggunakan:
  - **RESTful API (synchronous)**
  - **gRPC (high-performance RPC)**
  - **Event-Driven Architecture (RabbitMQ – asynchronous)**
- Mengukur metrik performa seperti **response time, throughput, dan error rate** menggunakan **k6**

---

## 🧩 Arsitektur Sistem
Setiap layanan (service) berdiri sendiri (*loosely coupled*), memiliki tanggung jawab spesifik, dan dapat dikembangkan serta diuji secara independen.

Komunikasi antar-service dilakukan melalui:
- **REST API (HTTP/JSON)** → komunikasi sinkron
- **gRPC (HTTP/2 + Protobuf)** → komunikasi sinkron berperforma tinggi
- **RabbitMQ** → komunikasi asinkron berbasis event

---

## 📦 Daftar Microservices

### 🔐 Auth-Service
Mengelola autentikasi dan otorisasi pengguna, termasuk:
- Login & registrasi
- Validasi JWT / token
- Role & permission pengguna  
Service ini menjadi *entry point* keamanan untuk layanan lain.

---

### 📰 Berita-Service
Mengelola konten berita dan informasi promosi e-commerce, meliputi:
- CRUD berita
- Publikasi dan arsip berita
- Konsumsi data oleh aplikasi web dan mobile

---

### 🏬 Gudang-Service
Mengelola data gudang penyimpanan produk, termasuk:
- Informasi lokasi gudang
- Relasi gudang dengan stok dan produk
- Sinkronisasi data stok lintas gudang

---

### 📦 Produk-Service
Mengelola data utama produk, seperti:
- Informasi produk
- Kategori dan deskripsi
- Integrasi dengan harga dan stok  
Service ini menjadi referensi utama data produk.

---

### 💰 HargaProduk-Service
Mengelola harga produk secara terpisah dari data produk, meliputi:
- Harga normal dan promo
- Perubahan harga berbasis waktu
- Mendukung fleksibilitas pricing strategy

---

### 📊 Stok-Service
Mengelola ketersediaan stok produk, termasuk:
- Penambahan dan pengurangan stok
- Sinkronisasi dengan gudang
- Event stok berubah menggunakan RabbitMQ

---

### 🧾 PurchaseOrder-Service
Mengelola proses **Purchase Order (PO)** dari supplier, meliputi:
- Pembuatan PO
- Penerimaan barang
- Trigger event untuk update stok

---

### 🛒 Keranjang-Service
Mengelola keranjang belanja pengguna:
- Menambah & menghapus produk
- Validasi stok sebelum checkout
- Optimasi performa untuk request tinggi

---

### 📦 Order-Service
Mengelola pesanan pengguna, termasuk:
- Pembuatan order
- Status order (pending, paid, shipped)
- Integrasi dengan checkout dan notifikasi

---

### 🔄 MutasiStok-Service
Mencatat seluruh pergerakan stok, meliputi:
- Mutasi masuk & keluar
- Audit log stok
- Event-driven update menggunakan RabbitMQ

---

### 📈 Statistik-Service
Mengelola data analitik dan statistik sistem:
- Penjualan
- Produk terlaris
- Aktivitas pengguna  
Service ini dioptimalkan untuk query baca (*read-heavy*).

---

### 💳 Checkout-Service
Mengelola proses checkout pengguna:
- Validasi keranjang
- Konfirmasi pembayaran
- Trigger event order & notifikasi

---

### 🔔 WebPushNotifikasi-Service
Mengirim notifikasi ke aplikasi web:
- Status order
- Promo
- Informasi sistem  
Menggunakan **event dari RabbitMQ**.

---

### 📱 MobilePushNotifikasi-Service
Mengirim push notification ke aplikasi mobile:
- Order update
- Promo & pengumuman
- Sinkron dengan event sistem

---

## 🛠️ Teknologi yang Digunakan
- **Bahasa**: Golang
- **Framework**: Gin (REST API)
- **RPC**: gRPC
- **Message Broker**: RabbitMQ
- **Database**: PostgreSQL, MongoDB
- **Containerization**: Docker
- **Orchestration**: Kubernetes
- **Performance Testing**: k6

---

## 📊 Pengujian Performa
Pengujian performa dilakukan untuk membandingkan:
- REST vs gRPC vs RabbitMQ
- Latency
- Throughput
- Error Rate

Hasil pengujian digunakan sebagai bahan analisis pada penelitian skripsi.

---

## 📌 Catatan
Repository ini dibuat untuk **kepentingan akademik dan penelitian**, serta dapat dikembangkan lebih lanjut sebagai sistem e-commerce skala besar.


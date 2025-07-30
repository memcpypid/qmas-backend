# qmas-backend
QMAS-M adalah sistem backend microservice untuk manajemen gudang, produk, dan distribusi air minum. Backend ini dibangun menggunakan **Golang**, **Gin**, **GORM**, dan **gRPC**, serta mengikuti prinsip desain **clean architecture & modular microservices**.

---

## 🚀 Tech Stack

| Layer        | Teknologi            |
|--------------|----------------------|
| Bahasa       | Go (Golang)          |
| Web Framework| Gin Gonic            |
| ORM          | GORM                 |
| RPC Comm     | gRPC (Protocol Buffers) |
| DB           | MySQL / PostgreSQL   |
| Auth         | JWT, CSRF, AES Cookie |
| Deployment   | Docker (optional)    |

---

## 📁 Struktur Microservice

```bash
qmas-backend/
│
├── auth-service/        # Service untuk autentikasi dan manajemen user
├── gudang-service/      # Service untuk manajemen gudang dan stok
├── produk-service/      # Service untuk manajemen produk
├── gateway-api/         # (Opsional) API Gateway (Gin Reverse Proxy / gRPC Gateway)
├── proto/               # File .proto untuk komunikasi antar service
└── docs/                # Dokumentasi API & arsitektur

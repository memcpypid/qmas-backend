# ────────────────────────────────────────────────────────────
#  Dev runner — jalankan satu service sekaligus di local
#  Infrastructure (postgres, redis, minio, mongo) tetap di Docker
#
#  Cara pakai:
#    make infra          → start infrastructure di Docker
#    make dev-auth       → jalankan auth-service di local
#    make dev-order      → jalankan order-service di local
#    make dev-gateway    → jalankan api-gateway di local
#    make run-all        → jalankan SEMUA services sekaligus (background)
#    make stop-all       → kill semua service yang jalan di background
#    make migrate-all    → jalankan migration semua service (env development)
#    make refresh-all    → drop + remigrate semua service (DEV ONLY!)
#    make seed-all       → jalankan seed semua service (env development)
#    make proto-gen      → generate *.pb.go dari proto/ dan distribusikan
# ────────────────────────────────────────────────────────────

SERVICES = api-gateway auth-service berita-service cart-service gudang-service \
           mutasi-stok-service notification-service order-service produk-service \
           purchase-order-service statistik-service stok-service

MIGRATABLE = auth-service berita-service cart-service gudang-service \
             mutasi-stok-service notification-service order-service produk-service \
             purchase-order-service statistik-service stok-service

SEEDABLE = auth-service berita-service cart-service gudang-service \
           mutasi-stok-service notification-service order-service produk-service \
           purchase-order-service statistik-service stok-service

.PHONY: infra stop-infra dev-gateway dev-auth dev-berita dev-cart dev-gudang \
        dev-notification dev-order dev-produk dev-statistik dev-stok dev-po \
        dev-mutasi run-all stop-all logs-all migrate-all refresh-all seed-all proto-gen

# ── Infrastructure ────────────────────────────────────────────
infra:
	docker compose up -d postgres redis minio mongo
	@echo "✓ Infrastructure siap: postgres:55432 | redis:56379 | minio:59000 | mongo:27017"

stop-infra:
	docker compose stop postgres redis minio mongo

# ── Individual services ───────────────────────────────────────
dev-gateway:
	cd api-gateway && go run ./cmd/server -env development

dev-auth:
	cd auth-service && go run ./cmd/server -env development

dev-berita:
	cd berita-service && go run ./cmd/server -env development

dev-cart:
	cd cart-service && go run ./cmd/server -env development

dev-gudang:
	cd gudang-service && go run ./cmd/server -env development

dev-notification:
	cd notification-service && go run ./cmd/server -env development

dev-order:
	cd order-service && go run ./cmd/server -env development

dev-produk:
	cd produk-service && go run ./cmd/server -env development

dev-statistik:
	cd statistik-service && go run ./cmd/server -env development

dev-stok:
	cd stok-service && go run ./cmd/server -env development

dev-po:
	cd purchase-order-service && go run ./cmd/server -env development

dev-mutasi:
	cd mutasi-stok-service && go run ./cmd/server -env development

# ── Run semua sekaligus (background) ─────────────────────────
run-all: infra
	@mkdir -p .dev-logs
	@for svc in $(SERVICES); do \
		echo "→ Starting $$svc ..."; \
		(cd $$svc && go run ./cmd/server -env development > ../.dev-logs/$$svc.log 2>&1) & \
		echo $$! >> .dev-pids; \
	done
	@echo ""
	@echo "✓ Semua service berjalan di background"
	@echo "  Lihat log : make logs-all"
	@echo "  Stop semua: make stop-all"

stop-all:
	@if [ -f .dev-pids ]; then \
		while IFS= read -r pid; do \
			kill "$$pid" 2>/dev/null || true; \
		done < .dev-pids; \
		rm -f .dev-pids; \
	fi
	@pkill -f "go run ./cmd/server" 2>/dev/null || true
	@pkill -f "server -env development" 2>/dev/null || true
	@rm -rf .dev-logs
	@echo "✓ Semua service dihentikan"

logs-all:
	@echo "=== Tailing semua service logs ==="
	@tail -f .dev-logs/*.log 2>/dev/null || echo "Tidak ada log ditemukan. Jalankan 'make run-all' dulu."

# ── Migration ────────────────────────────────────────────────
migrate-all:
	@echo "Menjalankan migration semua service..."
	@failed=""; \
	for svc in $(MIGRATABLE); do \
		printf "  %-30s" "$$svc ..."; \
		if (cd $$svc && go run ./cmd/migrate -env development > /dev/null 2>&1); then \
			echo "✓"; \
		else \
			echo "✗ GAGAL"; \
			failed="$$failed $$svc"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo ""; \
		echo "Service yang gagal:$$failed"; \
		exit 1; \
	else \
		echo ""; \
		echo "✓ Semua migration selesai"; \
	fi

# ── Refresh (drop + remigrate, dev only) ─────────────────────
refresh-all:
	@echo "Menjalankan refresh semua service (hanya di environment development)..."
	@failed=""; \
	for svc in $(MIGRATABLE); do \
		printf "  %-30s" "$$svc ..."; \
		if (cd $$svc && go run ./cmd/refresh -env development > /dev/null 2>&1); then \
			echo "✓"; \
		else \
			echo "✗ GAGAL"; \
			failed="$$failed $$svc"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo "Service yang gagal:$$failed"; exit 1; \
	else \
		echo "✓ Semua refresh selesai"; \
	fi

# ── Seed ─────────────────────────────────────────────────────
seed-all:
	@echo "Menjalankan seed semua service..."
	@failed=""; \
	for svc in $(SEEDABLE); do \
		printf "  %-30s" "$$svc ..."; \
		if (cd $$svc && go run ./cmd/seed -env development > /dev/null 2>&1); then \
			echo "✓"; \
		else \
			echo "✗ GAGAL"; \
			failed="$$failed $$svc"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then \
		echo "Service yang gagal:$$failed"; exit 1; \
	else \
		echo "✓ Semua seed selesai"; \
	fi

# ── Proto ─────────────────────────────────────────────────────
# Kebutuhan: brew install protobuf
#            go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#            go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
proto-gen:
	@echo "Generate proto files..."
	@bash proto/generate.sh

# ── Build & Docker ────────────────────────────────────────────
build-all:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-restart:
	docker compose down && docker compose up -d

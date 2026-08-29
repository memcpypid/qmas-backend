#!/bin/sh

set -eu

root_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
runtime_dir="$root_dir/.dev"
log_dir="$runtime_dir/logs"
bin_dir="$runtime_dir/bin"
pid_file="$runtime_dir/services.pid"

db_host=${DEV_DB_HOST:-127.0.0.1}
db_port=${DEV_DB_PORT:-55432}
db_user=${DEV_DB_USER:-root}
db_password=${DEV_DB_PASSWORD:-r00t54321@}
db_name=${DEV_DB_NAME:-skripsi}
redis_addr=${DEV_REDIS_ADDR:-127.0.0.1:56379}
mongo_uri=${DEV_MONGO_URI:-mongodb://admin:admin@127.0.0.1:27017/?authSource=admin}

if [ -f "$pid_file" ]; then
  echo "Development stack sudah memiliki PID file. Jalankan ./scripts/dev-native-down.sh terlebih dahulu." >&2
  exit 1
fi

mkdir -p "$log_dir" "$bin_dir"
: > "$pid_file"

check_port() {
  name=$1
  host=$2
  port=$3
  if ! nc -z "$host" "$port" >/dev/null 2>&1; then
    echo "$name belum aktif di $host:$port" >&2
    exit 1
  fi
}

check_port "PostgreSQL" "$db_host" "$db_port"
check_port "Redis" "${redis_addr%:*}" "${redis_addr##*:}"
check_port "MongoDB" "127.0.0.1" "27017"

load_environment() {
  service=$1
  set -a
  # shellcheck disable=SC1090
  . "$root_dir/$service/.env.production"
  set +a

  export GIN_MODE=debug
  export DB_HOST="$db_host" DB_PORT="$db_port" DB_USER="$db_user"
  export DB_PASSWORD="$db_password" DB_NAME="$db_name" DB_SSL_MODE=disable
  export REDIS_ADDR="$redis_addr" MONGO_URI="$mongo_uri"
  export GRPC_AUTH=127.0.0.1:9001 GRPC_GUDANG=127.0.0.1:9003
  export GRPC_PRODUK=127.0.0.1:9006 GRPC_STOK=127.0.0.1:9008
  export AUTH_SERVICE_URL=http://127.0.0.1:8001
  export BERITA_SERVICE_URL=http://127.0.0.1:8002
  export GUDANG_SERVICE_URL=http://127.0.0.1:8003
  export NOTIFICATION_SERVICE_URL=http://127.0.0.1:8004
  export ORDER_SERVICE_URL=http://127.0.0.1:8005
  export PRODUK_SERVICE_URL=http://127.0.0.1:8006
  export STATISTIK_SERVICE_URL=http://127.0.0.1:8007
  export STOK_SERVICE_URL=http://127.0.0.1:8008
  export CART_SERVICE_URL=http://127.0.0.1:8009
  export PURCHASE_ORDER_SERVICE_URL=http://127.0.0.1:8010
  export MUTASI_STOK_SERVICE_URL=http://127.0.0.1:8011
  export HTTP_AUTH_URL=http://127.0.0.1:8001
  export HTTP_GUDANG_URL=http://127.0.0.1:8003
  export HTTP_PRODUK_URL=http://127.0.0.1:8006
  export HTTP_STOK_URL=http://127.0.0.1:8008
}

run_migration() {
  service=$1
  echo "Migrasi $service..."
  (
    load_environment "$service"
    cd "$root_dir/$service"
    exec go run ./cmd/migrate -env development
  )
}

run_service() {
  service=$1
  echo "Build dan menyalakan $service..."
  (
    cd "$root_dir/$service"
    GOCACHE="${GOCACHE:-$runtime_dir/go-build-cache}" go build -o "$bin_dir/$service" ./cmd/server
  )
  (
    load_environment "$service"
    cd "$root_dir/$service"
    exec "$bin_dir/$service" -env development
  ) >"$log_dir/$service.log" 2>&1 &
  echo "$! $service" >> "$pid_file"
}

if [ "${SKIP_MIGRATIONS:-0}" != "1" ]; then
  for service in auth-service gudang-service produk-service stok-service cart-service order-service purchase-order-service mutasi-stok-service notification-service berita-service statistik-service; do
    run_migration "$service"
  done
fi

for service in auth-service gudang-service produk-service stok-service berita-service notification-service order-service cart-service statistik-service purchase-order-service mutasi-stok-service api-gateway; do
  run_service "$service"
done

echo "Development stack berjalan. API Gateway: http://localhost:8000"
echo "Log: ./scripts/dev-native-logs.sh"

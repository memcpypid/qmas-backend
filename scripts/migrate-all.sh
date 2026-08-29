#!/bin/sh

set -eu

environment="${1:-production}"
services="auth-service gudang-service produk-service stok-service cart-service order-service purchase-order-service mutasi-stok-service notification-service berita-service statistik-service"

case "$environment" in
  development|production|test)
    ;;
  *)
    echo "Environment tidak valid: $environment" >&2
    echo "Gunakan: development, production, atau test" >&2
    exit 2
    ;;
esac

echo "Menyiapkan PostgreSQL dan MongoDB..."
docker compose up -d --wait postgres mongo

echo "Membangun image migrator..."
docker compose build $services

for service in $services; do
  echo "Menjalankan migrasi $service..."
  docker compose run --rm --no-deps "$service" ./migrate -env "$environment"
done

echo "Seluruh migrasi selesai."

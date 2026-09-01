#!/usr/bin/env bash
# generate.sh — Generate dan distribusikan semua proto file ke setiap service yang membutuhkan
#
# Kebutuhan:
#   brew install protobuf
#   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
#   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
#
# Cara pakai (dari root Microservice/):
#   bash proto/generate.sh

set -e

PROTO_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(dirname "$PROTO_DIR")"

echo "→ Menggenerate proto files..."

# Temporary output dir
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

generate_and_distribute() {
    local proto_file="$1"     # e.g. auth.proto
    local svc_name="$2"       # e.g. auth-service
    local consumers=("${@:3}") # services that consume this proto

    echo ""
    echo "  [$svc_name] Generating $proto_file..."

    # Generate into temp dir
    protoc \
        --proto_path="$PROTO_DIR" \
        --go_out="$TMP_DIR" \
        --go_opt=module="${svc_name}/${svc_name}" \
        --go-grpc_out="$TMP_DIR" \
        --go-grpc_opt=module="${svc_name}/${svc_name}" \
        "$PROTO_DIR/$proto_file"

    # Copy generated files to the owning service
    local out_dir="${ROOT_DIR}/${svc_name}/${svc_name}/proto"
    mkdir -p "$out_dir"
    cp "${TMP_DIR}/proto/"*.go "$out_dir/"
    echo "    ✓ ${svc_name}/${svc_name}/proto/"

    # Distribute to each consuming service
    for consumer in "${consumers[@]}"; do
        local consumer_dir="${ROOT_DIR}/${consumer}/${svc_name}/proto"
        mkdir -p "$consumer_dir"
        cp "${TMP_DIR}/proto/"*.go "$consumer_dir/"
        echo "    ✓ ${consumer}/${svc_name}/proto/"
    done

    # Clean TMP for next iteration
    rm -rf "${TMP_DIR:?}/proto"
}

# ── auth-service ──────────────────────────────────────────────
generate_and_distribute "auth.proto" "auth-service" \
    berita-service \
    gudang-service \
    notification-service \
    order-service \
    produk-service \
    statistik-service \
    stok-service

# ── gudang-service ────────────────────────────────────────────
generate_and_distribute "gudang.proto" "gudang-service" \
    mutasi-stok-service \
    order-service \
    produk-service \
    purchase-order-service \
    stok-service

# ── produk-service ────────────────────────────────────────────
generate_and_distribute "produk.proto" "produk-service" \
    cart-service \
    mutasi-stok-service \
    order-service \
    purchase-order-service \
    stok-service

# ── stok-service ──────────────────────────────────────────────
generate_and_distribute "stok.proto" "stok-service" \
    mutasi-stok-service \
    order-service \
    produk-service \
    purchase-order-service

# ── notification-service ──────────────────────────────────────
generate_and_distribute "notification.proto" "notification-service" \
    order-service

echo ""
echo "✓ Semua proto berhasil digenerate dan didistribusikan."
echo ""
echo "CATATAN: Jika menggunakan vendor/ (mutasi-stok-service, purchase-order-service),"
echo "         jalankan 'go mod vendor' di dalam service tersebut setelah ini."

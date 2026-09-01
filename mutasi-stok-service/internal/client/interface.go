package client

import (
	"context"

	"mutasi-stok-service/internal/entity"
)

// Provider defines the inter-service communication contract.
// Both HTTP and gRPC clients implement this interface.
type Provider interface {
	GudangByID(ctx context.Context, id string) (entity.GudangInfo, error)
	GudangByUser(ctx context.Context, userID string) ([]entity.GudangInfo, error)
	ProdukByID(ctx context.Context, id string) (entity.ProdukInfo, error)
	Available(ctx context.Context, gudangID, produkID string) (int, error)
	Transact(ctx context.Context, gudangID, produkID, jenis string, jumlah int, key string) error
}

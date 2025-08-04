package grpcclient

import (
	"context"
	"gudang-service/config"
	"gudang-service/produk-service/proto"

	"time"
)

func GetProdukByID(id string) (*proto.ProdukResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.ProdukGRPCClient.GetProdukByID(ctx, &proto.ProdukRequestByID{
		ProdukId: id,
	})
}

func GetProdukByIDList(produkIDs []string) (*proto.ProdukResponseList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.ProdukGRPCClient.GetProdukByIDList(ctx, &proto.ProdukRequestByIDList{
		ProdukId: produkIDs,
	})
}

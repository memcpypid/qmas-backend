package grpcclient

import (
	"context"
	"produk-service/config"
	"produk-service/stok-service/proto"
	"time"
)

func GetStokMasukHarian(gudangId string, produk_id string, tanggal string) (*proto.StokMasukHarianResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return config.StokGRPCClient.GetStokMasukHarian(ctx, &proto.StokQueryRequest{GudangId: gudangId, ProdukId: produk_id, Tanggal: tanggal})
}
func GetStokKeluarHarian(gudangId string, produk_id string, tanggal string) (*proto.StokKeluarHarianResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return config.StokGRPCClient.GetStokKeluarHarian(ctx, &proto.StokQueryRequest{GudangId: gudangId, ProdukId: produk_id, Tanggal: tanggal})
}
func GetStokPenjualan(tanggal string) (*proto.StokPenjualanResponseList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp, err := config.StokGRPCClient.GetStokPenjualan(ctx, &proto.StokPenjualanRequest{
		Tanggal: tanggal,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

package grpcclient

import (
	"context"
	"time"

	produkproto "stok-service/produk-service/proto"
	"stok-service/internal/dto"
	"stok-service/internal/service"
)

type produkGRPCClient struct {
	client produkproto.ProdukServiceClient
}

func NewProdukGRPCClient(client produkproto.ProdukServiceClient) service.ProdukClient {
	return &produkGRPCClient{client: client}
}

func (c *produkGRPCClient) GetProdukByID(id string) (*dto.ProdukInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.client.GetProdukByID(ctx, &produkproto.ProdukRequestByID{ProdukId: id})
	if err != nil {
		return nil, err
	}
	return toProdukInfo(resp), nil
}

func (c *produkGRPCClient) GetProdukByIDList(ids []string) (map[string]*dto.ProdukInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.client.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: ids})
	if err != nil {
		return nil, err
	}

	result := make(map[string]*dto.ProdukInfo, len(resp.Produk))
	for id, p := range resp.Produk {
		result[id] = toProdukInfo(p)
	}
	return result, nil
}

func toProdukInfo(p *produkproto.ProdukResponse) *dto.ProdukInfo {
	return &dto.ProdukInfo{
		ID:         p.Id,
		Nama:       p.Nama,
		KodeSKU:    p.KodeSku,
		Kemasan:    p.Kemasan,
		JumlahIsi:  int(p.JumlahIsi),
		Satuan:     p.Satuan,
		Deskripsi:  p.Deskripsi,
		Kategori:   p.Kategori,
		Harga:      p.Harga,
		FotoProduk: p.FotoProduk,
	}
}

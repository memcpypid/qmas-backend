package client

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	gudangproto "mutasi-stok-service/gudang-service/proto"
	produkproto "mutasi-stok-service/produk-service/proto"
	stokproto "mutasi-stok-service/stok-service/proto"

	"mutasi-stok-service/internal/entity"
)

type GRPCClients struct {
	gudang       gudangproto.GudangServiceClient
	produk       produkproto.ProdukServiceClient
	stok         stokproto.StokServiceClient
	httpFallback *Clients
	conns        []*grpc.ClientConn
}

func NewGRPC(gudangAddr, produkAddr, stokAddr, gudangHTTP, produkHTTP, stokHTTP string) (*GRPCClients, error) {
	addrs := []string{gudangAddr, produkAddr, stokAddr}
	conns := make([]*grpc.ClientConn, 0, 3)
	for _, addr := range addrs {
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			for _, c := range conns {
				_ = c.Close()
			}
			return nil, fmt.Errorf("grpc dial %s: %w", addr, err)
		}
		conns = append(conns, conn)
	}
	return &GRPCClients{
		gudang:       gudangproto.NewGudangServiceClient(conns[0]),
		produk:       produkproto.NewProdukServiceClient(conns[1]),
		stok:         stokproto.NewStokServiceClient(conns[2]),
		httpFallback: New(gudangHTTP, produkHTTP, stokHTTP),
		conns:        conns,
	}, nil
}

func (c *GRPCClients) Close() error {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
	return nil
}

func (c *GRPCClients) GudangByID(ctx context.Context, id string) (entity.GudangInfo, error) {
	r, err := c.gudang.GetGudangByID(ctx, &gudangproto.GudangRequestByID{GudangId: id})
	if err != nil {
		return entity.GudangInfo{}, err
	}
	return entity.GudangInfo{
		ID:    r.GetId(),
		Nama:  r.GetNama(),
		Tipe:  r.GetTipe(),
		Aktif: r.GetAktif(),
	}, nil
}

// GudangByUser has no gRPC equivalent returning multiple gudangs; falls back to HTTP.
func (c *GRPCClients) GudangByUser(ctx context.Context, userID string) ([]entity.GudangInfo, error) {
	return c.httpFallback.GudangByUser(ctx, userID)
}

func (c *GRPCClients) ProdukByID(ctx context.Context, id string) (entity.ProdukInfo, error) {
	r, err := c.produk.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: []string{id}})
	if err != nil {
		return entity.ProdukInfo{}, err
	}
	p, ok := r.GetProduk()[id]
	if !ok {
		return entity.ProdukInfo{}, fmt.Errorf("produk %s tidak ditemukan", id)
	}
	return entity.ProdukInfo{
		ID:    p.GetId(),
		Nama:  p.GetNama(),
		Harga: p.GetHarga(),
	}, nil
}

func (c *GRPCClients) Available(ctx context.Context, gudangID, produkID string) (int, error) {
	r, err := c.stok.GetStokMasukHarian(ctx, &stokproto.StokQueryRequest{
		GudangId: gudangID,
		ProdukId: produkID,
		Tanggal:  time.Now().Format("2006-01-02"),
	})
	if err != nil {
		return 0, err
	}
	return int(r.GetStokAkhirBaik()), nil
}

func (c *GRPCClients) Transact(ctx context.Context, gudangID, produkID, jenis string, jumlah int, key string) error {
	v, ok := stokproto.JenisTransaksi_value[jenis]
	if !ok {
		return fmt.Errorf("jenis transaksi tidak dikenal: %s", jenis)
	}
	r, err := c.stok.TransaksiStok(ctx, &stokproto.TransaksiStokRequest{
		GudangId:   gudangID,
		ProdukId:   produkID,
		Tanggal:    time.Now().Format("2006-01-02"),
		Jenis:      stokproto.JenisTransaksi(v),
		Jumlah:     int32(jumlah),
		Keterangan: "operation_key=" + key,
	})
	if err != nil {
		return err
	}
	if !r.GetSuccess() {
		return fmt.Errorf("transaksi stok gagal: %s", r.GetMessage())
	}
	return nil
}

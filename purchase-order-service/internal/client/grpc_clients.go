package client

import (
	"context"
	"fmt"
	"purchase-order-service/internal/port"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	gudangproto "purchase-order-service/gudang-service/proto"
	produkproto "purchase-order-service/produk-service/proto"
	stokproto "purchase-order-service/stok-service/proto"
)

type grpcClients struct {
	gudang     gudangproto.GudangServiceClient
	produk     produkproto.ProdukServiceClient
	stok       stokproto.StokServiceClient
	gudangMeta *httpClients
	produkMeta *httpClients
	stokMeta   *httpClients
	conns      []*grpc.ClientConn
}

func NewGRPC(gudangAddr, produkAddr, stokAddr, gudangHTTP, produkHTTP, stokHTTP string) (*grpcClients, error) {
	addrs := []string{gudangAddr, produkAddr, stokAddr}
	conns := make([]*grpc.ClientConn, 0, 3)
	for _, addr := range addrs {
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			for _, c := range conns {
				_ = c.Close()
			}
			return nil, err
		}
		conns = append(conns, conn)
	}
	return &grpcClients{gudang: gudangproto.NewGudangServiceClient(conns[0]), produk: produkproto.NewProdukServiceClient(conns[1]), stok: stokproto.NewStokServiceClient(conns[2]), gudangMeta: NewHTTP(gudangHTTP, "", ""), produkMeta: NewHTTP("", produkHTTP, ""), stokMeta: NewHTTP("", "", stokHTTP), conns: conns}, nil
}
func (c *grpcClients) Transfer(ctx context.Context, asal, tujuan string, items []port.TransferItem, operationKey string) error {
	return c.stokMeta.Transfer(ctx, asal, tujuan, items, operationKey)
}
func (c *grpcClients) PricesByCategory(ctx context.Context, category string, ids []string) (map[string]float64, error) {
	return c.produkMeta.PricesByCategory(ctx, category, ids)
}
func (c *grpcClients) Close() error {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
	return nil
}
func (c *grpcClients) ByID(ctx context.Context, id string) (port.Gudang, error) {
	r, err := c.gudang.GetGudangByID(ctx, &gudangproto.GudangRequestByID{GudangId: id})
	if err != nil {
		return port.Gudang{}, err
	}
	meta, err := c.gudangMeta.ByID(ctx, id)
	if err != nil {
		return port.Gudang{}, err
	}
	meta.ID = r.GetId()
	meta.Nama = r.GetNama()
	meta.Aktif = r.GetAktif()
	return meta, nil
}
func (c *grpcClients) ByUserID(ctx context.Context, id string) (port.Gudang, error) {
	r, err := c.gudang.GetGudangByUserID(ctx, &gudangproto.GudangRequestByUserID{UserId: id})
	if err != nil {
		return port.Gudang{}, err
	}
	meta, err := c.gudangMeta.ByID(ctx, r.GetId())
	if err != nil {
		return port.Gudang{}, err
	}
	meta.ID = r.GetId()
	meta.Nama = r.GetNama()
	meta.Aktif = r.GetAktif()
	return meta, nil
}
func (c *grpcClients) ByUserIDs(ctx context.Context, id string) ([]port.Gudang, error) {
	return c.gudangMeta.ByUserIDs(ctx, id)
}
func (c *grpcClients) ByIDs(ctx context.Context, ids []string) (map[string]port.Produk, error) {
	r, err := c.produk.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: ids})
	if err != nil {
		return nil, err
	}
	out := make(map[string]port.Produk, len(r.GetProduk()))
	for id, p := range r.GetProduk() {
		out[id] = port.Produk{ID: p.GetId(), Nama: p.GetNama(), Harga: p.GetHarga()}
	}
	return out, nil
}
func (c *grpcClients) Available(ctx context.Context, gudangID, produkID string) (int, error) {
	r, err := c.stok.GetStokMasukHarian(ctx, &stokproto.StokQueryRequest{GudangId: gudangID, ProdukId: produkID, Tanggal: time.Now().Format("2006-01-02")})
	if err != nil {
		return 0, err
	}
	return int(r.GetStokAkhirBaik()), nil
}
func (c *grpcClients) Transact(ctx context.Context, gudangID, produkID, jenis string, jumlah int, operationKey string) error {
	v, ok := stokproto.JenisTransaksi_value[jenis]
	if !ok {
		return fmt.Errorf("jenis stok tidak dikenal: %s", jenis)
	}
	r, err := c.stok.TransaksiStok(ctx, &stokproto.TransaksiStokRequest{GudangId: gudangID, ProdukId: produkID, Tanggal: time.Now().Format("2006-01-02"), Jenis: stokproto.JenisTransaksi(v), Jumlah: int32(jumlah), Keterangan: "operation_key=" + operationKey})
	if err != nil {
		return err
	}
	if !r.GetSuccess() {
		return fmt.Errorf("transaksi stok gagal: %s", r.GetMessage())
	}
	return nil
}

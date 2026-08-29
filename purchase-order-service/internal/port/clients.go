package port

import "context"

type Gudang struct {
	ID, Nama, Tipe string
	Aktif          bool
}
type Produk struct {
	ID, Nama string
	Harga    float64
}

type GudangClient interface {
	ByID(context.Context, string) (Gudang, error)
	ByUserID(context.Context, string) (Gudang, error)
	ByUserIDs(context.Context, string) ([]Gudang, error)
}
type ProdukClient interface {
	ByIDs(context.Context, []string) (map[string]Produk, error)
	PricesByCategory(context.Context, string, []string) (map[string]float64, error)
}
type StokClient interface {
	Available(context.Context, string, string) (int, error)
	Transact(context.Context, string, string, string, int, string) error
	Transfer(context.Context, string, string, []TransferItem, string) error
}
type TransferItem struct {
	ProdukID string `json:"produk_id"`
	Jumlah   int    `json:"jumlah"`
}
type Closers interface{ Close() error }

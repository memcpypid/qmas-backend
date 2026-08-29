package entity

type CheckoutItemInput struct {
	ProdukID        string  `json:"produk_id" binding:"required,uuid"`
	NamaProduk      string  `json:"nama_produk"`
	GudangID        string  `json:"gudang_id" binding:"required,uuid"`
	NamaGudang      string  `json:"nama_gudang"`
	Quantity        int     `json:"quantity" binding:"required,gt=0"`
	KeranjangID     *string `json:"keranjang_id,omitempty"`
	KeranjangItemID *string `json:"keranjang_item_id,omitempty"`
}
type CheckoutItem struct {
	ProdukID        string   `json:"produk_id"`
	NamaProduk      string   `json:"nama_produk"`
	KodeSKU         string   `json:"kode_sku"`
	Kemasan         string   `json:"kemasan"`
	Satuan          string   `json:"satuan"`
	JumlahIsi       int32    `json:"jumlah_isi"`
	Kategori        string   `json:"kategori"`
	FotoProduk      []string `json:"foto_produk"`
	GudangID        string   `json:"gudang_id"`
	NamaGudang      string   `json:"nama_gudang"`
	Quantity        int      `json:"quantity"`
	Harga           float64  `json:"harga"`
	Subtotal        float64  `json:"subtotal"`
	KeranjangID     *string  `json:"keranjang_id,omitempty"`
	KeranjangItemID *string  `json:"keranjang_item_id,omitempty"`
}
type ProdukInfo struct {
	ID         string   `json:"id"`
	Nama       string   `json:"nama"`
	KodeSKU    string   `json:"kode_sku"`
	Kemasan    string   `json:"kemasan"`
	Satuan     string   `json:"satuan"`
	JumlahIsi  int32    `json:"jumlah_isi"`
	Kategori   string   `json:"kategori"`
	Harga      float64  `json:"harga"`
	FotoProduk []string `json:"foto_produk"`
}
type GudangInfo struct {
	ID     string `json:"id"`
	Nama   string `json:"nama"`
	Alamat string `json:"alamat"`
	Aktif  bool   `json:"aktif"`
}
type GudangGroup struct {
	GudangID   string         `json:"gudang_id"`
	NamaGudang string         `json:"nama_gudang"`
	Gudang     GudangInfo     `json:"gudang"`
	Items      []CheckoutItem `json:"items"`
}
type CheckoutResponse struct {
	Checkout   []*GudangGroup `json:"checkout"`
	GrandTotal float64        `json:"grand_total"`
}

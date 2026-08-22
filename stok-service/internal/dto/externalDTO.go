package dto

// GudangInfo adalah DTO respons dari gudang-service.
type GudangInfo struct {
	ID        string `json:"id"`
	Nama      string `json:"nama"`
	Alamat    string `json:"alamat"`
	DaerahID  string `json:"daerah_id"`
	WilayahID string `json:"wilayah_id"`
	Aktif     bool   `json:"aktif"`
}

// ProdukInfo adalah DTO respons dari produk-service.
type ProdukInfo struct {
	ID         string   `json:"id"`
	Nama       string   `json:"nama"`
	KodeSKU    string   `json:"kode_sku"`
	Kemasan    string   `json:"kemasan"`
	JumlahIsi  int      `json:"jumlah_isi"`
	Satuan     string   `json:"satuan"`
	Deskripsi  string   `json:"deskripsi"`
	Kategori   string   `json:"kategori"`
	Harga      float64  `json:"harga"`
	FotoProduk []string `json:"foto_produk"`
}

// AuthInfo adalah DTO respons dari auth-service.
type AuthInfo struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

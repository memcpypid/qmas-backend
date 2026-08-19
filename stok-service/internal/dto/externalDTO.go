package dto

// GudangInfo adalah DTO respons dari gudang-service.
type GudangInfo struct {
	ID        string
	Nama      string
	Alamat    string
	DaerahID  string
	WilayahID string
	Aktif     bool
}

// ProdukInfo adalah DTO respons dari produk-service.
type ProdukInfo struct {
	ID         string
	Nama       string
	KodeSKU    string
	Kemasan    string
	JumlahIsi  int
	Satuan     string
	Deskripsi  string
	Kategori   string
	Harga      float64
	FotoProduk []string
}

// AuthInfo adalah DTO respons dari auth-service.
type AuthInfo struct {
	UserID string
	Role   string
}

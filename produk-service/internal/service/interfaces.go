package service

import "produk-service/internal/entity"

type ProdukRepository interface {
	GetAll(limit, offset int, startDate, endDate string) ([]entity.Produk, int64, error)
	GetByID(id string) (*entity.Produk, error)
	Create(produk *entity.Produk) error
	Update(produk *entity.Produk) error
	Delete(id string) error
	DeleteFoto(id string) error
	GetFoto(id string) (*entity.ProdukFoto, error)
	GetByIDList(ids []string) ([]entity.Produk, error)
	GetAllFoto() ([]entity.ProdukFoto, error)
	GetAllKemasanProduk() ([]entity.KemasanProduk, error)
	GetAllSatuanProduk() ([]entity.SatuanProduk, error)
	GetAllKategoriProduk() ([]entity.KategoriProduk, error)
	GetKemasanWithCount() ([]FilterCount, error)
	GetKategoriWithCount() ([]FilterCount, error)
	GetFilterProvinsi() ([]WilayahRow, error)
	GetFilterKota(wilayahID string) ([]DaerahRow, error)
	GetFilterGudangByWilayah(wilayahID string) ([]GudangRow, error)
	GetWilayahIDByUserGudang(userID string) (string, error)
}

type ProdukService interface {
	GetAll(limit, offset int, startDate, endDate string) ([]entity.Produk, int64, error)
	GetByID(id string) (*entity.Produk, error)
	Create(input CreateProdukInput) (*entity.Produk, error)
	Update(id string, input UpdateProdukInput) (*entity.Produk, error)
	Delete(id string) error
	DeleteFoto(id string) error
	GetFoto(id string) (*entity.ProdukFoto, error)
	GetByIDList(ids []string) ([]entity.Produk, error)
	GetAllFoto() ([]entity.ProdukFoto, error)
	GetAllKemasanProduk() ([]entity.KemasanProduk, error)
	GetAllSatuanProduk() ([]entity.SatuanProduk, error)
	GetAllKategoriProduk() ([]entity.KategoriProduk, error)
	GetKemasanWithCount() ([]FilterCount, error)
	GetKategoriWithCount() ([]FilterCount, error)
	GetFilterProvinsi() ([]WilayahRow, error)
	GetFilterKota(wilayahID string) ([]DaerahRow, error)
	GetFilterGudangByUser(userID string) ([]GudangRow, error)
}

type FilterCount struct {
	Nama  string `json:"nama"`
	Total int64  `json:"total"`
}

type WilayahRow struct {
	ID   string `json:"id"`
	Nama string `json:"nama"`
	Kode string `json:"kode"`
}

type DaerahRow struct {
	ID        string `json:"id"`
	Nama      string `json:"nama"`
	WilayahID string `json:"wilayah_id"`
}

type GudangRow struct {
	ID     string `json:"id"`
	Nama   string `json:"nama"`
	Alamat string `json:"alamat"`
}

type CreateProdukInput struct {
	Nama      string
	Kemasan   string
	JumlahIsi int
	Satuan    string
	KodeSKU   string
	Deskripsi string
	Kategori  string
	Harga     float64
	FotoURLs  []FotoInput
}

type UpdateProdukInput struct {
	Nama      string
	Kemasan   string
	JumlahIsi int
	Satuan    string
	KodeSKU   string
	Deskripsi string
	Kategori  string
	Harga     float64
	FotoURLs  []FotoInput
}

type FotoInput struct {
	URL     string
	IsUtama bool
}

// --- Harga ---

type KategoriHargaRepository interface {
	GetAll() ([]entity.KategoriHarga, error)
	GetByID(id string) (*entity.KategoriHarga, error)
	Create(k *entity.KategoriHarga) error
	Update(k *entity.KategoriHarga) error
	Delete(id string) error
}

type HargaRepository interface {
	GetAll(hargaDefault *bool, gudangID string) ([]entity.HargaKategori, error)
	GetByID(id string) (*entity.HargaKategori, error)
	GetByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error)
	GetDefaultByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error)
	ExistsByKategoriProdukGudang(kategoriID, produkID, gudangID string) (bool, error)
	Create(h *entity.HargaKategori) error
	Update(h *entity.HargaKategori) error
	Delete(id string) error
	GetByCategoryNameAndProducts(name string, produkIDs []string) (map[string]float64, error)
}

type HargaService interface {
	GetAllKategoriHarga() ([]entity.KategoriHarga, error)
	GetKategoriHargaByID(id string) (*entity.KategoriHarga, error)
	CreateKategoriHarga(input CreateKategoriHargaInput) (*entity.KategoriHarga, error)
	UpdateKategoriHarga(id string, input CreateKategoriHargaInput) (*entity.KategoriHarga, error)
	DeleteKategoriHarga(id string) error

	GetAllHargaKategori(hargaDefault *bool, gudangID string) ([]entity.HargaKategori, error)
	GetHargaKategoriByID(id string) (*entity.HargaKategori, error)
	GetHargaByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error)
	CreateHargaKategori(input CreateHargaKategoriInput) (*entity.HargaKategori, error)
	UpdateHargaKategori(id string, input CreateHargaKategoriInput) (*entity.HargaKategori, error)
	DeleteHargaKategori(id string) error
	GetPricesByCategory(name string, produkIDs []string) (map[string]float64, error)
}

type CreateKategoriHargaInput struct {
	Nama      string
	Kode      string
	Deskripsi string
}

type CreateHargaKategoriInput struct {
	ProdukID     string
	KategoriID   string
	GudangID     string
	Harga        float64
	Kode         string
	HargaDefault bool
	Role         string
}

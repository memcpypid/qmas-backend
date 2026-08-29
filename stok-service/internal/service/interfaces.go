package service

import (
	"stok-service/internal/dto"
	"stok-service/internal/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StokRepository mendefinisikan kontrak akses data.
type StokRepository interface {
	FindStokMasukByKey(gudangID, produkID uuid.UUID, tanggal time.Time) (*entity.StokMasukHarian, error)
	FindStokMasukListByGudangDate(gudangID uuid.UUID, tanggal time.Time) ([]entity.StokMasukHarian, error)
	FindAllStokMasukByGudang(gudangID uuid.UUID) ([]entity.StokMasukHarian, error)
	FindStokMasukByDate(tanggal time.Time) ([]entity.StokMasukHarian, error)
	GetDistinctProdukIDsMasuk(gudangID uuid.UUID, tanggal time.Time) ([]string, error)
	CreateStokMasuk(stok *entity.StokMasukHarian) error
	SaveStokMasuk(stok *entity.StokMasukHarian) error

	FindStokKeluarByKey(gudangID, produkID uuid.UUID, tanggal time.Time) (*entity.StokKeluarHarian, error)
	FindStokKeluarListByGudangDate(gudangID uuid.UUID, tanggal time.Time) ([]entity.StokKeluarHarian, error)
	FindAllStokKeluarByGudang(gudangID uuid.UUID) ([]entity.StokKeluarHarian, error)
	FindStokKeluarByDate(tanggal time.Time) ([]entity.StokKeluarHarian, error)
	GetDistinctProdukIDsKeluar(gudangID uuid.UUID, tanggal time.Time) ([]string, error)
	CreateStokKeluar(stok *entity.StokKeluarHarian) error
	SaveStokKeluar(stok *entity.StokKeluarHarian) error

	CreateLogMasuk(log *entity.LogStokMasuk) error
	CreateLogKeluar(log *entity.LogStokKeluar) error

	FindMutasiByID(id string) (*entity.MutasiStok, error)
	FindMutasiByGudangTujuan(gudangTujuanID uuid.UUID, tanggal time.Time) ([]entity.MutasiStok, error)
	FindMutasiByGudangAsal(gudangAsalID uuid.UUID, tanggal time.Time) ([]entity.MutasiStok, error)
	CreateMutasi(mutasi *entity.MutasiStok) error
	SaveMutasi(mutasi *entity.MutasiStok) error
	FindLogKeluarByStokAndMutasi(stokKeluarID, mutasiID uuid.UUID) (*entity.LogStokKeluar, error)
	SaveLogKeluar(log *entity.LogStokKeluar) error

	WithTx(tx *gorm.DB) StokRepository
}

// GudangClient mendefinisikan kontrak ke gudang-service.
type GudangClient interface {
	GetGudangByID(id string) (*dto.GudangInfo, error)
	GetGudangByUserID(userID string) (*dto.GudangInfo, error)
}

// ProdukClient mendefinisikan kontrak ke produk-service.
type ProdukClient interface {
	GetProdukByID(id string) (*dto.ProdukInfo, error)
	GetProdukByIDList(ids []string) (map[string]*dto.ProdukInfo, error)
}

// AuthClient mendefinisikan kontrak ke auth-service.
type AuthClient interface {
	ValidateToken(token string) (*dto.AuthInfo, error)
}

// StokService mendefinisikan operasi bisnis stok masuk/keluar.
type StokService interface {
	ClaimOperation(operationKey string) (alreadyCompleted bool, err error)
	CompleteOperation(operationKey string) error
	ReleaseOperation(operationKey string) error
	CreateStokMasuk(input dto.CreateStokMasukInput) (*entity.StokMasukHarian, error)
	CreateStokKeluar(input dto.CreateStokKeluarInput) (*entity.StokKeluarHarian, error)
	GetStokGudang(input dto.GetStokGudangInput) ([]dto.StokGudangResult, error)
	GetAllStokProdukGudang(userID string) ([]dto.StokGudangResult, error)
	GetStokProdukGudangTerbaru(userID string) ([]dto.StokGudangResult, error)
	GetStokMasuk(userID string, tanggal time.Time) ([]dto.StokGudangResult, error)
	GetStokKeluar(userID string, tanggal time.Time) ([]dto.StokGudangResult, error)
	TransferMutasi(operationKey, gudangAsalID, gudangTujuanID string, items []TransferItem) error
	BatalkanMutasi(gudangID, produkID string, jumlah int, keterangan string) error
}

type TransferItem struct {
	ProdukID string `json:"produk_id"`
	Jumlah   int    `json:"jumlah"`
}

// MutasiService mendefinisikan operasi bisnis mutasi stok.
type MutasiService interface {
	CreateMutasiStok(input dto.CreateMutasiInput) (*entity.MutasiStok, error)
	TerimaMutasiStok(mutasiID, verifikatorID string) (*entity.MutasiStok, error)
	TolakMutasiStok(mutasiID, verifikatorID string) (*entity.MutasiStok, error)
	GetMutasiGudangMasuk(userID string, tanggal time.Time) ([]dto.MutasiListResult, error)
	GetMutasiGudangKeluar(userID string, tanggal time.Time) ([]dto.MutasiListResult, error)
	ProsesMutasiStok(mutasiID, userID string) (*entity.MutasiStok, error)
	KirimMutasiStok(mutasiID, userID string) (*entity.MutasiStok, error)
}

package repository

import (
	"stok-service/internal/entity"
	"stok-service/internal/service"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// dayRange returns [start, end) for a single calendar day so queries
// can use the composite index on (gudang_id, produk_id, tanggal) instead
// of DATE(tanggal) which is a function call and prevents index usage.
func dayRange(t time.Time) (time.Time, time.Time) {
	y, m, d := t.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	end := start.Add(24 * time.Hour)
	return start, end
}

type stokRepository struct {
	db *gorm.DB
}

func NewStokRepository(db *gorm.DB) service.StokRepository {
	return &stokRepository{db: db}
}

func (r *stokRepository) WithTx(tx *gorm.DB) service.StokRepository {
	return &stokRepository{db: tx}
}

func (r *stokRepository) FindStokMasukByKey(gudangID, produkID uuid.UUID, tanggal time.Time) (*entity.StokMasukHarian, error) {
	var stok entity.StokMasukHarian
	start, end := dayRange(tanggal)
	err := r.db.
		Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, produkID, start, end).
		First(&stok).Error
	if err != nil {
		return nil, err
	}
	return &stok, nil
}

func (r *stokRepository) FindStokMasukListByGudangDate(gudangID uuid.UUID, tanggal time.Time) ([]entity.StokMasukHarian, error) {
	var list []entity.StokMasukHarian
	start, end := dayRange(tanggal)
	err := r.db.Preload("LogsMasuk").
		Where("gudang_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, start, end).
		Find(&list).Error
	return list, err
}

func (r *stokRepository) FindAllStokMasukByGudang(gudangID uuid.UUID) ([]entity.StokMasukHarian, error) {
	var list []entity.StokMasukHarian
	err := r.db.Preload("LogsMasuk").Where("gudang_id = ?", gudangID).Find(&list).Error
	return list, err
}

func (r *stokRepository) FindStokMasukByDate(tanggal time.Time) ([]entity.StokMasukHarian, error) {
	var list []entity.StokMasukHarian
	start, end := dayRange(tanggal)
	err := r.db.
		Where("tanggal >= ? AND tanggal < ?", start, end).
		Order("stok_akhir_baik ASC").
		Find(&list).Error
	return list, err
}

func (r *stokRepository) GetDistinctProdukIDsMasuk(gudangID uuid.UUID, tanggal time.Time) ([]string, error) {
	var ids []string
	start, end := dayRange(tanggal)
	err := r.db.Model(&entity.StokMasukHarian{}).
		Where("gudang_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, start, end).
		Pluck("DISTINCT produk_id", &ids).Error
	return ids, err
}

func (r *stokRepository) CreateStokMasuk(stok *entity.StokMasukHarian) error {
	return r.db.Create(stok).Error
}

func (r *stokRepository) SaveStokMasuk(stok *entity.StokMasukHarian) error {
	return r.db.Save(stok).Error
}

func (r *stokRepository) FindStokKeluarByKey(gudangID, produkID uuid.UUID, tanggal time.Time) (*entity.StokKeluarHarian, error) {
	var stok entity.StokKeluarHarian
	start, end := dayRange(tanggal)
	err := r.db.
		Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, produkID, start, end).
		First(&stok).Error
	if err != nil {
		return nil, err
	}
	return &stok, nil
}

func (r *stokRepository) FindStokKeluarListByGudangDate(gudangID uuid.UUID, tanggal time.Time) ([]entity.StokKeluarHarian, error) {
	var list []entity.StokKeluarHarian
	start, end := dayRange(tanggal)
	err := r.db.Preload("LogsKeluar").
		Where("gudang_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, start, end).
		Find(&list).Error
	return list, err
}

func (r *stokRepository) FindAllStokKeluarByGudang(gudangID uuid.UUID) ([]entity.StokKeluarHarian, error) {
	var list []entity.StokKeluarHarian
	err := r.db.Preload("LogsKeluar").Where("gudang_id = ?", gudangID).Find(&list).Error
	return list, err
}

func (r *stokRepository) FindStokKeluarByDate(tanggal time.Time) ([]entity.StokKeluarHarian, error) {
	var list []entity.StokKeluarHarian
	start, end := dayRange(tanggal)
	err := r.db.
		Where("tanggal >= ? AND tanggal < ?", start, end).
		Find(&list).Error
	return list, err
}

func (r *stokRepository) GetDistinctProdukIDsKeluar(gudangID uuid.UUID, tanggal time.Time) ([]string, error) {
	var ids []string
	start, end := dayRange(tanggal)
	err := r.db.Model(&entity.StokKeluarHarian{}).
		Where("gudang_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, start, end).
		Pluck("DISTINCT produk_id", &ids).Error
	return ids, err
}

func (r *stokRepository) CreateStokKeluar(stok *entity.StokKeluarHarian) error {
	return r.db.Create(stok).Error
}

func (r *stokRepository) SaveStokKeluar(stok *entity.StokKeluarHarian) error {
	return r.db.Save(stok).Error
}

func (r *stokRepository) CreateLogMasuk(log *entity.LogStokMasuk) error {
	return r.db.Create(log).Error
}

func (r *stokRepository) CreateLogKeluar(log *entity.LogStokKeluar) error {
	return r.db.Create(log).Error
}

func (r *stokRepository) FindMutasiByID(id string) (*entity.MutasiStok, error) {
	var mutasi entity.MutasiStok
	err := r.db.First(&mutasi, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &mutasi, nil
}

func (r *stokRepository) FindMutasiByGudangTujuan(gudangTujuanID uuid.UUID, tanggal time.Time) ([]entity.MutasiStok, error) {
	var list []entity.MutasiStok
	start, end := dayRange(tanggal)
	err := r.db.
		Where("gudang_tujuan_id = ? AND tanggal >= ? AND tanggal < ?", gudangTujuanID, start, end).
		Find(&list).Error
	return list, err
}

func (r *stokRepository) FindMutasiByGudangAsal(gudangAsalID uuid.UUID, tanggal time.Time) ([]entity.MutasiStok, error) {
	var list []entity.MutasiStok
	start, end := dayRange(tanggal)
	err := r.db.
		Where("gudang_asal_id = ? AND tanggal >= ? AND tanggal < ?", gudangAsalID, start, end).
		Find(&list).Error
	return list, err
}

func (r *stokRepository) CreateMutasi(mutasi *entity.MutasiStok) error {
	return r.db.Create(mutasi).Error
}

func (r *stokRepository) SaveMutasi(mutasi *entity.MutasiStok) error {
	return r.db.Save(mutasi).Error
}

func (r *stokRepository) FindLogKeluarByStokAndMutasi(stokKeluarID, mutasiID uuid.UUID) (*entity.LogStokKeluar, error) {
	var log entity.LogStokKeluar
	err := r.db.
		Where("stok_keluar_harian_id = ? AND mutasi_stok_id = ?", stokKeluarID, mutasiID).
		First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *stokRepository) SaveLogKeluar(log *entity.LogStokKeluar) error {
	return r.db.Save(log).Error
}

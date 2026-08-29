package repository

import (
	"produk-service/internal/entity"
	"produk-service/internal/service"

	"gorm.io/gorm"
)

type kategoriHargaRepository struct{ db *gorm.DB }
type hargaRepository struct{ db *gorm.DB }

func NewKategoriHargaRepository(db *gorm.DB) service.KategoriHargaRepository {
	return &kategoriHargaRepository{db: db}
}

func NewHargaRepository(db *gorm.DB) service.HargaRepository {
	return &hargaRepository{db: db}
}

// --- KategoriHarga ---

func (r *kategoriHargaRepository) GetAll() ([]entity.KategoriHarga, error) {
	var list []entity.KategoriHarga
	err := r.db.Order("nama ASC").Find(&list).Error
	return list, err
}

func (r *kategoriHargaRepository) GetByID(id string) (*entity.KategoriHarga, error) {
	var k entity.KategoriHarga
	err := r.db.First(&k, "id = ?", id).Error
	return &k, err
}

func (r *kategoriHargaRepository) Create(k *entity.KategoriHarga) error {
	return r.db.Create(k).Error
}

func (r *kategoriHargaRepository) Update(k *entity.KategoriHarga) error {
	return r.db.Save(k).Error
}

func (r *kategoriHargaRepository) Delete(id string) error {
	return r.db.Delete(&entity.KategoriHarga{}, "id = ?", id).Error
}

// --- HargaKategori ---

func (r *hargaRepository) GetAll(hargaDefault *bool, gudangID string) ([]entity.HargaKategori, error) {
	var list []entity.HargaKategori
	q := r.db.Preload("Kategori")
	if hargaDefault != nil {
		q = q.Where("harga_default = ?", *hargaDefault)
	}
	if gudangID != "" {
		q = q.Where("gudang_id = ?", gudangID)
	}
	err := q.Find(&list).Error
	return list, err
}
func (r *hargaRepository) GetByCategoryNameAndProducts(name string, produkIDs []string) (map[string]float64, error) {
	var list []entity.HargaKategori
	err := r.db.Joins("JOIN kategori_hargas kh ON kh.id = harga_kategoris.kategori_id").
		Where("kh.nama = ? AND harga_kategoris.produk_id IN ?", name, produkIDs).Find(&list).Error
	out := make(map[string]float64, len(list))
	for _, h := range list {
		out[h.ProdukID.String()] = h.Harga
	}
	return out, err
}

func (r *hargaRepository) GetByID(id string) (*entity.HargaKategori, error) {
	var h entity.HargaKategori
	err := r.db.Preload("Kategori").First(&h, "id = ?", id).Error
	return &h, err
}

func (r *hargaRepository) GetByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error) {
	var h entity.HargaKategori
	err := r.db.First(&h, "kategori_id = ? AND produk_id = ?", kategoriID, produkID).Error
	return &h, err
}

func (r *hargaRepository) GetDefaultByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error) {
	var h entity.HargaKategori
	err := r.db.First(&h, "kategori_id = ? AND produk_id = ? AND harga_default = true", kategoriID, produkID).Error
	return &h, err
}

func (r *hargaRepository) ExistsByKategoriProdukGudang(kategoriID, produkID, gudangID string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.HargaKategori{}).
		Where("kategori_id = ? AND produk_id = ? AND gudang_id = ?", kategoriID, produkID, gudangID).
		Count(&count).Error
	return count > 0, err
}

func (r *hargaRepository) Create(h *entity.HargaKategori) error {
	return r.db.Create(h).Error
}

func (r *hargaRepository) Update(h *entity.HargaKategori) error {
	return r.db.Save(h).Error
}

func (r *hargaRepository) Delete(id string) error {
	return r.db.Delete(&entity.HargaKategori{}, "id = ?", id).Error
}

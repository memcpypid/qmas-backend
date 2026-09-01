package repository

import (
	"produk-service/internal/entity"
	"produk-service/internal/service"

	"gorm.io/gorm"
)

type produkRepository struct {
	db *gorm.DB
}

func NewProdukRepository(db *gorm.DB) service.ProdukRepository {
	return &produkRepository{db: db}
}

func (r *produkRepository) GetAll(limit, offset int, startDate, endDate string) ([]entity.Produk, int64, error) {
	var list []entity.Produk
	var total int64
	q := r.db.Preload("FotoProduk").Model(&entity.Produk{})
	if startDate != "" && endDate != "" {
		q = q.Where("created_at BETWEEN ? AND ?", startDate+" 00:00:00", endDate+" 23:59:59")
	}
	q.Count(&total)
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *produkRepository) GetByID(id string) (*entity.Produk, error) {
	var p entity.Produk
	err := r.db.Preload("FotoProduk").First(&p, "id = ?", id).Error
	return &p, err
}

func (r *produkRepository) GetByIDList(ids []string) ([]entity.Produk, error) {
	var list []entity.Produk
	err := r.db.Preload("FotoProduk").Where("id IN ?", ids).Find(&list).Error
	return list, err
}

func (r *produkRepository) Create(p *entity.Produk) error {
	return r.db.Create(p).Error
}

func (r *produkRepository) Update(p *entity.Produk) error {
	return r.db.Session(&gorm.Session{FullSaveAssociations: true}).Save(p).Error
}

func (r *produkRepository) Delete(id string) error {
	r.db.Delete(&entity.ProdukFoto{}, "produk_id = ?", id)
	return r.db.Delete(&entity.Produk{}, "id = ?", id).Error
}

func (r *produkRepository) DeleteFoto(id string) error {
	return r.db.Delete(&entity.ProdukFoto{}, "id = ?", id).Error
}

func (r *produkRepository) GetFoto(id string) (*entity.ProdukFoto, error) {
	var foto entity.ProdukFoto
	err := r.db.First(&foto, "id = ?", id).Error
	return &foto, err
}

func (r *produkRepository) GetAllFoto() ([]entity.ProdukFoto, error) {
	var list []entity.ProdukFoto
	err := r.db.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *produkRepository) GetDistinctKemasan() ([]string, error) {
	var result []string
	err := r.db.Model(&entity.Produk{}).Distinct("kemasan").Order("kemasan").Pluck("kemasan", &result).Error
	return result, err
}

func (r *produkRepository) GetDistinctSatuan() ([]string, error) {
	var result []string
	err := r.db.Model(&entity.Produk{}).Distinct("satuan").Order("satuan").Pluck("satuan", &result).Error
	return result, err
}

func (r *produkRepository) GetDistinctKategori() ([]string, error) {
	var result []string
	err := r.db.Model(&entity.Produk{}).Distinct("kategori").Order("kategori").Pluck("kategori", &result).Error
	return result, err
}

func (r *produkRepository) GetKemasanWithCount() ([]service.FilterCount, error) {
	var rows []struct {
		Kemasan string
		Total   int64
	}
	err := r.db.Model(&entity.Produk{}).
		Select("kemasan, COUNT(*) as total").
		Group("kemasan").
		Order("kemasan").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]service.FilterCount, len(rows))
	for i, r := range rows {
		result[i] = service.FilterCount{Nama: r.Kemasan, Total: r.Total}
	}
	return result, nil
}

func (r *produkRepository) GetKategoriWithCount() ([]service.FilterCount, error) {
	var rows []struct {
		Kategori string
		Total    int64
	}
	err := r.db.Model(&entity.Produk{}).
		Select("kategori, COUNT(*) as total").
		Group("kategori").
		Order("kategori").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]service.FilterCount, len(rows))
	for i, r := range rows {
		result[i] = service.FilterCount{Nama: r.Kategori, Total: r.Total}
	}
	return result, nil
}

func (r *produkRepository) GetFilterProvinsi() ([]service.WilayahRow, error) {
	var rows []struct {
		ID   string
		Nama string
		Kode string
	}
	err := r.db.Raw("SELECT id::text, nama, kode FROM wilayahs ORDER BY nama").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]service.WilayahRow, len(rows))
	for i, r := range rows {
		result[i] = service.WilayahRow{ID: r.ID, Nama: r.Nama, Kode: r.Kode}
	}
	return result, nil
}

func (r *produkRepository) GetFilterKota(wilayahID string) ([]service.DaerahRow, error) {
	var rows []struct {
		ID        string
		Nama      string
		WilayahID string
	}
	err := r.db.Raw("SELECT id::text, nama, wilayah_id::text FROM daerahs WHERE wilayah_id = ? ORDER BY nama", wilayahID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]service.DaerahRow, len(rows))
	for i, r := range rows {
		result[i] = service.DaerahRow{ID: r.ID, Nama: r.Nama, WilayahID: r.WilayahID}
	}
	return result, nil
}

func (r *produkRepository) GetFilterGudangByWilayah(wilayahID string) ([]service.GudangRow, error) {
	var rows []struct {
		ID     string
		Nama   string
		Alamat string
	}
	var q string
	var args []interface{}
	if wilayahID != "" {
		q = "SELECT id::text, nama, alamat FROM gudangs WHERE wilayah_id = ? AND aktif = true ORDER BY nama"
		args = []interface{}{wilayahID}
	} else {
		q = "SELECT id::text, nama, alamat FROM gudangs WHERE aktif = true ORDER BY nama"
	}
	err := r.db.Raw(q, args...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]service.GudangRow, len(rows))
	for i, r := range rows {
		result[i] = service.GudangRow{ID: r.ID, Nama: r.Nama, Alamat: r.Alamat}
	}
	return result, nil
}

func (r *produkRepository) GetWilayahIDByUserGudang(userID string) (string, error) {
	var wilayahID string
	err := r.db.Raw(`
		SELECT g.wilayah_id::text FROM gudangs g
		JOIN gudang_users gu ON g.id = gu.gudang_id
		WHERE gu.user_id = ? LIMIT 1
	`, userID).Scan(&wilayahID).Error
	return wilayahID, err
}

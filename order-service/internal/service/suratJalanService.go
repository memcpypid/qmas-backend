package service

import (
	"errors"
	"order-service/internal/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type suratJalanService struct {
	repo SuratJalanRepository
	db   *gorm.DB
}

func NewSuratJalanService(repo SuratJalanRepository, db *gorm.DB) SuratJalanService {
	return &suratJalanService{repo: repo, db: db}
}

func (s *suratJalanService) GetAll(limit, offset int) ([]entity.SuratJalan, int64, error) {
	return s.repo.GetAll(limit, offset)
}

func (s *suratJalanService) GetByID(id string) (*entity.SuratJalan, error) {
	return s.repo.GetByID(id)
}

func (s *suratJalanService) GetByPOID(poID string) ([]entity.SuratJalan, error) {
	return s.repo.GetByPOID(poID)
}

func (s *suratJalanService) Create(input CreateSuratJalanInput) (*entity.SuratJalan, error) {
	var po entity.PurchaseOrder
	if err := s.db.Select("id", "status").First(&po, "id = ?", input.POID).Error; err != nil {
		return nil, errors.New("purchase order tidak ditemukan")
	}
	if po.Status != "DIKIRIM" && po.Status != "SELESAI" {
		return nil, errors.New("surat jalan hanya bisa dibuat untuk PO yang sudah dikirim atau selesai")
	}

	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		tanggal = time.Now()
	}
	poID, _ := uuid.Parse(input.POID)
	dibuatOlehID, _ := uuid.Parse(input.DibuatOlehID)

	sj := &entity.SuratJalan{
		ID:               uuid.New(),
		NomorSurat:       input.NomorSurat,
		Tanggal:          tanggal,
		POID:             poID,
		Customer:         input.Customer,
		Alamat:           input.Alamat,
		Telepon:          input.Telepon,
		DibuatOlehID:     dibuatOlehID,
		Keuangan:         input.Keuangan,
		Logistik:         input.Logistik,
		Driver:           input.Driver,
		CustomerPenerima: input.CustomerPenerima,
	}
	for _, item := range input.Items {
		produkID, _ := uuid.Parse(item.ProdukID)
		sj.Items = append(sj.Items, entity.SuratJalanItem{
			ID:           uuid.New(),
			SuratJalanID: sj.ID,
			ProdukID:     produkID,
			Jumlah:       item.Jumlah,
			Satuan:       item.Satuan,
			Keterangan:   item.Keterangan,
		})
	}
	return sj, s.repo.Create(sj)
}

func (s *suratJalanService) Update(id string, input CreateSuratJalanInput) (*entity.SuratJalan, error) {
	sj, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	tanggal, err := time.Parse("2006-01-02", input.Tanggal)
	if err != nil {
		tanggal = time.Now()
	}
	sj.NomorSurat = input.NomorSurat
	sj.Tanggal = tanggal
	sj.Customer = input.Customer
	sj.Alamat = input.Alamat
	sj.Telepon = input.Telepon
	sj.Keuangan = input.Keuangan
	sj.Logistik = input.Logistik
	sj.Driver = input.Driver
	sj.CustomerPenerima = input.CustomerPenerima
	sj.Items = nil

	var newItems []entity.SuratJalanItem
	for _, item := range input.Items {
		produkID, _ := uuid.Parse(item.ProdukID)
		newItems = append(newItems, entity.SuratJalanItem{
			ID:           uuid.New(),
			SuratJalanID: sj.ID,
			ProdukID:     produkID,
			Jumlah:       item.Jumlah,
			Satuan:       item.Satuan,
			Keterangan:   item.Keterangan,
		})
	}

	tx := s.db.Begin()
	if err := tx.Save(sj).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if err := tx.Where("surat_jalan_id = ?", sj.ID).Delete(&entity.SuratJalanItem{}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}
	if len(newItems) > 0 {
		if err := tx.Create(&newItems).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return s.repo.GetByID(id)
}

func (s *suratJalanService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *suratJalanService) GetByUser(userID string) ([]entity.SuratJalan, error) {
	return s.repo.GetByUser(userID)
}

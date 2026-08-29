package service

import (
	"errors"
	"produk-service/internal/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type hargaService struct {
	kategoriRepo KategoriHargaRepository
	hargaRepo    HargaRepository
}

func NewHargaService(kategoriRepo KategoriHargaRepository, hargaRepo HargaRepository) HargaService {
	return &hargaService{kategoriRepo: kategoriRepo, hargaRepo: hargaRepo}
}

func (s *hargaService) GetAllKategoriHarga() ([]entity.KategoriHarga, error) {
	return s.kategoriRepo.GetAll()
}

func (s *hargaService) GetKategoriHargaByID(id string) (*entity.KategoriHarga, error) {
	return s.kategoriRepo.GetByID(id)
}

func (s *hargaService) CreateKategoriHarga(input CreateKategoriHargaInput) (*entity.KategoriHarga, error) {
	k := &entity.KategoriHarga{
		ID:        uuid.New(),
		Nama:      input.Nama,
		Kode:      input.Kode,
		Deskripsi: input.Deskripsi,
	}
	return k, s.kategoriRepo.Create(k)
}

func (s *hargaService) UpdateKategoriHarga(id string, input CreateKategoriHargaInput) (*entity.KategoriHarga, error) {
	k, err := s.kategoriRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	k.Nama = input.Nama
	k.Kode = input.Kode
	k.Deskripsi = input.Deskripsi
	return k, s.kategoriRepo.Update(k)
}

func (s *hargaService) DeleteKategoriHarga(id string) error {
	return s.kategoriRepo.Delete(id)
}

func (s *hargaService) GetAllHargaKategori(hargaDefault *bool, gudangID string) ([]entity.HargaKategori, error) {
	return s.hargaRepo.GetAll(hargaDefault, gudangID)
}

func (s *hargaService) GetHargaKategoriByID(id string) (*entity.HargaKategori, error) {
	return s.hargaRepo.GetByID(id)
}

func (s *hargaService) GetHargaByKategoriAndProduk(kategoriID, produkID string) (*entity.HargaKategori, error) {
	return s.hargaRepo.GetByKategoriAndProduk(kategoriID, produkID)
}

func (s *hargaService) CreateHargaKategori(input CreateHargaKategoriInput) (*entity.HargaKategori, error) {
	exists, err := s.hargaRepo.ExistsByKategoriProdukGudang(input.KategoriID, input.ProdukID, input.GudangID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("harga untuk produk dan kategori di gudang ini sudah ada")
	}

	h := &entity.HargaKategori{
		ID:         uuid.New(),
		KategoriID: uuid.MustParse(input.KategoriID),
		ProdukID:   uuid.MustParse(input.ProdukID),
		Harga:      input.Harga,
		Kode:       input.Kode,
	}

	isMarketing := input.Role == "admin_marketing"
	h.HargaDefault = isMarketing

	if !isMarketing {
		defaultHarga, err := s.hargaRepo.GetDefaultByKategoriAndProduk(input.KategoriID, input.ProdukID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("harga default untuk produk ini belum ditentukan oleh marketing")
		}
		if err != nil {
			return nil, err
		}
		if input.Harga > defaultHarga.Harga {
			return nil, errors.New("harga melebihi harga default yang ditentukan marketing")
		}
		gid := uuid.MustParse(input.GudangID)
		h.GudangID = &gid
	}

	return h, s.hargaRepo.Create(h)
}

func (s *hargaService) UpdateHargaKategori(id string, input CreateHargaKategoriInput) (*entity.HargaKategori, error) {
	h, err := s.hargaRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	h.ProdukID = uuid.MustParse(input.ProdukID)
	h.KategoriID = uuid.MustParse(input.KategoriID)
	h.Harga = input.Harga
	h.Kode = input.Kode
	h.HargaDefault = input.Role == "admin_marketing"
	if input.GudangID != "" {
		gid := uuid.MustParse(input.GudangID)
		h.GudangID = &gid
	}
	return h, s.hargaRepo.Update(h)
}

func (s *hargaService) DeleteHargaKategori(id string) error {
	return s.hargaRepo.Delete(id)
}
func (s *hargaService) GetPricesByCategory(name string, produkIDs []string) (map[string]float64, error) {
	return s.hargaRepo.GetByCategoryNameAndProducts(name, produkIDs)
}

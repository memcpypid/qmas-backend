package service

import (
	"fmt"
	"produk-service/internal/entity"

	"github.com/google/uuid"
)

type produkService struct {
	repo ProdukRepository
}

func NewProdukService(repo ProdukRepository) ProdukService {
	return &produkService{repo: repo}
}

func (s *produkService) GetAll(limit, offset int, startDate, endDate string) ([]entity.Produk, int64, error) {
	return s.repo.GetAll(limit, offset, startDate, endDate)
}

func (s *produkService) GetByID(id string) (*entity.Produk, error) {
	return s.repo.GetByID(id)
}

func (s *produkService) GetByIDList(ids []string) ([]entity.Produk, error) {
	return s.repo.GetByIDList(ids)
}

func (s *produkService) Create(input CreateProdukInput) (*entity.Produk, error) {
	id := uuid.New()
	p := &entity.Produk{
		ID: id, Nama: input.Nama, Kemasan: input.Kemasan,
		JumlahIsi: input.JumlahIsi, Satuan: input.Satuan, KodeSKU: input.KodeSKU,
		Deskripsi: input.Deskripsi, Kategori: input.Kategori, Harga: input.Harga,
		Slug: fmt.Sprintf("%s-%s-%s", input.Nama, input.Kemasan, input.Kategori),
	}
	for i, f := range input.FotoURLs {
		p.FotoProduk = append(p.FotoProduk, entity.ProdukFoto{
			ID: uuid.New(), ProdukID: id, URL: f.URL, IsUtama: i == 0,
		})
	}
	return p, s.repo.Create(p)
}

func (s *produkService) Update(id string, input UpdateProdukInput) (*entity.Produk, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if input.Nama != "" {
		p.Nama = input.Nama
	}
	if input.Kemasan != "" {
		p.Kemasan = input.Kemasan
	}
	if input.JumlahIsi > 0 {
		p.JumlahIsi = input.JumlahIsi
	}
	if input.Satuan != "" {
		p.Satuan = input.Satuan
	}
	if input.KodeSKU != "" {
		p.KodeSKU = input.KodeSKU
	}
	if input.Deskripsi != "" {
		p.Deskripsi = input.Deskripsi
	}
	if input.Kategori != "" {
		p.Kategori = input.Kategori
	}
	if input.Harga > 0 {
		p.Harga = input.Harga
	}
	for _, f := range input.FotoURLs {
		p.FotoProduk = append(p.FotoProduk, entity.ProdukFoto{
			ID: uuid.New(), ProdukID: p.ID, URL: f.URL, IsUtama: f.IsUtama,
		})
	}
	p.Slug = fmt.Sprintf("%s-%s-%s", p.Nama, p.Kemasan, p.Kategori)
	return p, s.repo.Update(p)
}

func (s *produkService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *produkService) DeleteFoto(id string) error {
	return s.repo.DeleteFoto(id)
}

func (s *produkService) GetFoto(id string) (*entity.ProdukFoto, error) {
	return s.repo.GetFoto(id)
}

func (s *produkService) GetAllFoto() ([]entity.ProdukFoto, error) {
	return s.repo.GetAllFoto()
}

func (s *produkService) GetAllKemasanProduk() ([]entity.KemasanProduk, error) {
	return s.repo.GetAllKemasanProduk()
}

func (s *produkService) GetAllSatuanProduk() ([]entity.SatuanProduk, error) {
	return s.repo.GetAllSatuanProduk()
}

func (s *produkService) GetAllKategoriProduk() ([]entity.KategoriProduk, error) {
	return s.repo.GetAllKategoriProduk()
}

func (s *produkService) GetKemasanWithCount() ([]FilterCount, error) {
	return s.repo.GetKemasanWithCount()
}

func (s *produkService) GetKategoriWithCount() ([]FilterCount, error) {
	return s.repo.GetKategoriWithCount()
}

func (s *produkService) GetFilterProvinsi() ([]WilayahRow, error) {
	return s.repo.GetFilterProvinsi()
}

func (s *produkService) GetFilterKota(wilayahID string) ([]DaerahRow, error) {
	return s.repo.GetFilterKota(wilayahID)
}

func (s *produkService) GetFilterGudangByUser(userID string) ([]GudangRow, error) {
	wilayahID, err := s.repo.GetWilayahIDByUserGudang(userID)
	if err != nil || wilayahID == "" {
		return s.repo.GetFilterGudangByWilayah("")
	}
	return s.repo.GetFilterGudangByWilayah(wilayahID)
}

package service

import "gudang-service/internal/entity"

type gudangService struct {
	repo GudangRepository
}

func NewGudangService(repo GudangRepository) GudangService {
	return &gudangService{repo: repo}
}

func (s *gudangService) GetAll(limit, offset int, startDate, endDate string) ([]entity.Gudang, int64, error) {
	return s.repo.GetAll(limit, offset, startDate, endDate)
}

func (s *gudangService) GetByID(id string) (*entity.Gudang, error) {
	return s.repo.GetByID(id)
}

func (s *gudangService) GetByUserID(userID string) (*entity.Gudang, error) {
	return s.repo.GetByUserID(userID)
}

func (s *gudangService) GetMutasiList(userID string) ([]entity.Gudang, error) {
	return s.repo.GetMutasiList(userID)
}

func (s *gudangService) GetAllGudangPabrik() ([]entity.Gudang, error) {
	return s.repo.GetByTipe("PABRIK")
}

func (s *gudangService) GetAllGudangMarketing() ([]entity.Gudang, error) {
	return s.repo.GetByTipe("MARKETING")
}

func (s *gudangService) GetPabrikReturn(userID string) ([]entity.Gudang, error) {
	return s.repo.GetPabrikReturn(userID)
}

func (s *gudangService) Create(input CreateGudangInput) (*entity.Gudang, error) {
	tipe := input.Tipe
	if tipe == "" {
		tipe = "MARKETING"
	}
	gudang := &entity.Gudang{
		Nama:   input.Nama,
		Alamat: input.Alamat,
		Tipe:   tipe,
	}
	return gudang, s.repo.Create(gudang, input.UserIDs)
}

func (s *gudangService) Update(id string, input UpdateGudangInput) (*entity.Gudang, error) {
	return s.repo.Update(id, input)
}

func (s *gudangService) Delete(id string) error {
	return s.repo.Delete(id)
}

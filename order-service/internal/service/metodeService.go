package service

import (
	"order-service/internal/entity"

	"github.com/google/uuid"
)

type metodeService struct {
	repo MetodeRepository
}

func NewMetodeService(repo MetodeRepository) MetodeService {
	return &metodeService{repo: repo}
}

func (s *metodeService) GetAll() ([]entity.MetodePembayaran, error) {
	return s.repo.GetAll()
}

func (s *metodeService) GetByID(id string) (*entity.MetodePembayaran, error) {
	return s.repo.GetByID(id)
}

func (s *metodeService) Create(input CreateMetodeInput) (*entity.MetodePembayaran, error) {
	m := &entity.MetodePembayaran{
		ID:       uuid.New(),
		Nama:     input.Nama,
		Tipe:     input.Tipe,
		IsActive: input.IsActive,
	}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *metodeService) Update(id string, input CreateMetodeInput) error {
	m, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	m.Nama = input.Nama
	m.Tipe = input.Tipe
	m.IsActive = input.IsActive
	return s.repo.Update(id, m)
}

func (s *metodeService) Delete(id string) error {
	return s.repo.Delete(id)
}

func (s *metodeService) CreateDetail(metodeID string, input CreateDetailMetodeInput) (*entity.DetailMetodePembayaran, error) {
	mID, err := uuid.Parse(metodeID)
	if err != nil {
		return nil, err
	}
	d := &entity.DetailMetodePembayaran{
		ID:        uuid.New(),
		MetodeID:  mID,
		Label:     input.Label,
		Value:     input.Value,
		IsPrimary: input.IsPrimary,
		Url:       input.Url,
	}
	if err = s.repo.CreateDetail(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *metodeService) DeleteDetail(id string) error {
	return s.repo.DeleteDetail(id)
}

func (s *metodeService) GetAktif() ([]entity.MetodePembayaran, error) {
	return s.repo.GetAktif()
}

func (s *metodeService) ListDetailByMetode(metodeID string) ([]entity.DetailMetodePembayaran, error) {
	return s.repo.GetDetailsByMetodeID(metodeID)
}

func (s *metodeService) UpdateDetail(id string, input CreateDetailMetodeInput) error {
	d := &entity.DetailMetodePembayaran{
		Label:     input.Label,
		Value:     input.Value,
		IsPrimary: input.IsPrimary,
		Url:       input.Url,
	}
	return s.repo.UpdateDetail(id, d)
}

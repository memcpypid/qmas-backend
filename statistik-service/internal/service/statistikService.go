package service

import "errors"

type statistikService struct{ repo StatistikRepository }

func NewStatistikService(repo StatistikRepository) StatistikService {
	return &statistikService{repo: repo}
}

func (s *statistikService) GetHarian(userID, tanggal string) (*StatistikHarian, error) {
	ids, err := s.repo.GetGudangIDsByUserID(userID)
	if err != nil || len(ids) == 0 {
		return nil, errors.New("tidak ada gudang terdaftar untuk user ini")
	}
	return s.repo.GetStatistikHarian(ids, tanggal)
}

func (s *statistikService) GetBulanan(userID, bulan string) (*StatistikHarian, error) {
	ids, err := s.repo.GetGudangIDsByUserID(userID)
	if err != nil || len(ids) == 0 {
		return nil, errors.New("tidak ada gudang terdaftar untuk user ini")
	}
	return s.repo.GetStatistikBulanan(ids, bulan)
}

func (s *statistikService) GetLowStockAlert(userID string, minStok int) ([]LowStockAlert, error) {
	ids, err := s.repo.GetGudangIDsByUserID(userID)
	if err != nil || len(ids) == 0 {
		return nil, errors.New("tidak ada gudang terdaftar untuk user ini")
	}
	return s.repo.GetLowStockAlert(ids, minStok)
}

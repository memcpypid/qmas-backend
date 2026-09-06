package service

import (
	"context"
	"errors"
	authproto "gudang-service/auth-service/proto"
	"gudang-service/internal/entity"

	"github.com/google/uuid"
)

type gudangService struct {
	repo       GudangRepository
	authClient authproto.AuthServiceClient
}

func NewGudangService(repo GudangRepository, authClient authproto.AuthServiceClient) GudangService {
	return &gudangService{repo: repo, authClient: authClient}
}

// tipeFromRole memetakan role admin ke tipe gudang, sesuai aturan bisnis:
// admin_pabrik → PABRIK, admin_marketing → MARKETING, admin_gudang → PERWAKILAN.
func tipeFromRole(role string) string {
	switch role {
	case "admin_pabrik":
		return "PABRIK"
	case "admin_marketing":
		return "MARKETING"
	case "admin_gudang":
		return "PERWAKILAN"
	default:
		return ""
	}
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
func (s *gudangService) GetAllByUserID(userID string) ([]entity.Gudang, error) {
	return s.repo.GetAllByUserID(userID)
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
	tipe := ""
	if len(input.UserIDs) > 0 && s.authClient != nil {
		resp, err := s.authClient.UserData(context.Background(), &authproto.UserDataRequest{UserID: input.UserIDs[0]})
		if err == nil && resp.GetValid() {
			tipe = tipeFromRole(resp.GetRole())
		}
	}
	if tipe == "" {
		tipe = "MARKETING"
	}
	daerahID, err := uuid.Parse(input.DaerahID)
	if err != nil {
		return nil, errors.New("daerah_id tidak valid")
	}
	wilayahID, err := uuid.Parse(input.WilayahID)
	if err != nil {
		return nil, errors.New("wilayah_id tidak valid")
	}
	gudang := &entity.Gudang{
		Nama:      input.Nama,
		Alamat:    input.Alamat,
		Tipe:      tipe,
		DaerahID:  daerahID,
		WilayahID: wilayahID,
		Aktif:     true,
	}
	return gudang, s.repo.Create(gudang, input.UserIDs)
}

func (s *gudangService) Update(id string, input UpdateGudangInput) (*entity.Gudang, error) {
	return s.repo.Update(id, input)
}

func (s *gudangService) Delete(id string) error {
	return s.repo.Delete(id)
}

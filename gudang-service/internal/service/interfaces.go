package service

import "gudang-service/internal/entity"

type GudangRepository interface {
	GetAll(limit, offset int, startDate, endDate string) ([]entity.Gudang, int64, error)
	GetByID(id string) (*entity.Gudang, error)
	GetByUserID(userID string) (*entity.Gudang, error)
	GetAllByUserID(userID string) ([]entity.Gudang, error)
	GetMutasiList(userID string) ([]entity.Gudang, error)
	GetByTipe(tipe string) ([]entity.Gudang, error)
	GetPabrikReturn(userID string) ([]entity.Gudang, error)
	Create(gudang *entity.Gudang, userIDs []string) error
	Update(id string, input UpdateGudangInput) (*entity.Gudang, error)
	Delete(id string) error
}

type GudangService interface {
	GetAll(limit, offset int, startDate, endDate string) ([]entity.Gudang, int64, error)
	GetByID(id string) (*entity.Gudang, error)
	GetByUserID(userID string) (*entity.Gudang, error)
	GetAllByUserID(userID string) ([]entity.Gudang, error)
	GetMutasiList(userID string) ([]entity.Gudang, error)
	GetAllGudangPabrik() ([]entity.Gudang, error)
	GetAllGudangMarketing() ([]entity.Gudang, error)
	GetPabrikReturn(userID string) ([]entity.Gudang, error)
	Create(input CreateGudangInput) (*entity.Gudang, error)
	Update(id string, input UpdateGudangInput) (*entity.Gudang, error)
	Delete(id string) error
}

type CreateGudangInput struct {
	Nama      string
	Alamat    string
	Tipe      string
	DaerahID  string
	WilayahID string
	UserIDs   []string
}

type UpdateGudangInput struct {
	Nama      string
	Alamat    string
	Tipe      string
	DaerahID  string
	WilayahID string
	Aktif     bool
	UserIDs   []string
}

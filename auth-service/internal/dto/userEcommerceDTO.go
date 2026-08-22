package dto

import (
	"auth-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type AgenResponse struct {
	AgentID    uuid.UUID `json:"agent_id"`
	UserDataID uuid.UUID `json:"user_data_id"`
	NamaAgen   string    `json:"nama_agen"`
	Alamat     string    `json:"alamat"`
}

type DistributorResponse struct {
	DistributorID     uuid.UUID `json:"distributor_id"`
	UserDataID        uuid.UUID `json:"user_data_id"`
	NamaDistributor   string    `json:"nama_distributor"`
	Alamat            string    `json:"alamat"`
}

type DataUserEcommerceResponse struct {
	UserDataID   uuid.UUID             `json:"user_data_id"`
	UserID       uuid.UUID             `json:"userId"`
	NamaDepan    string                `json:"nama_depan"`
	NamaBelakang string                `json:"nama_belakang"`
	NoWA         string                `json:"no_wa"`
	Alamat       string                `json:"alamat"`
	Daerah       DaerahResponse        `json:"daerah"`
	Wilayah      WilayahResponse       `json:"wilayah"`
	DaerahID     uuid.UUID             `json:"daerah_id"`
	WilayahID    uuid.UUID             `json:"wilayah_id"`
	Agent        *AgenResponse         `json:"agent,omitempty"`
	Distributor  *DistributorResponse  `json:"distributor,omitempty"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

type UserEcommerceResponse struct {
	ID              uuid.UUID                  `json:"id"`
	Email           string                     `json:"email"`
	Role            string                     `json:"role"`
	Verified        bool                       `json:"verified"`
	TokenExpiredAt  *time.Time                 `json:"token_expired_at,omitempty"`
	LastLogin       *time.Time                 `json:"last_login,omitempty"`
	LastLogout      *time.Time                 `json:"last_logout,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
	DataUser        DataUserEcommerceResponse  `json:"data_user"`
	KategoriHargaID *uuid.UUID                 `json:"kategori_harga_id,omitempty"`
	GudangID        *uuid.UUID                 `json:"gudang_id,omitempty"`
}

func FromAgen(a *entity.Agen) *AgenResponse {
	if a == nil {
		return nil
	}
	return &AgenResponse{
		AgentID:    a.ID,
		UserDataID: a.UserDataID,
		NamaAgen:   a.NamaAgen,
		Alamat:     a.AlamatAgen,
	}
}

func FromDistributor(d *entity.Distributor) *DistributorResponse {
	if d == nil {
		return nil
	}
	return &DistributorResponse{
		DistributorID:   d.ID,
		UserDataID:      d.UserDataID,
		NamaDistributor: d.NamaDepan,
		Alamat:          d.AlamatDistributor,
	}
}

func FromDataUserEcommerce(d *entity.DataUserEcommerce) DataUserEcommerceResponse {
	return DataUserEcommerceResponse{
		UserDataID:   d.ID,
		UserID:       d.UserID,
		NamaDepan:    d.NamaDepan,
		NamaBelakang: d.NamaBelakang,
		NoWA:         d.NoWA,
		Alamat:       d.Alamat,
		Daerah:       FromDaerah(&d.Daerah),
		Wilayah:      FromWilayah(&d.Wilayah),
		DaerahID:     d.DaerahID,
		WilayahID:    d.WilayahID,
		Agent:        FromAgen(d.Agent),
		Distributor:  FromDistributor(d.Distributor),
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

func FromUserEcommerce(u *entity.UserEcommerce) UserEcommerceResponse {
	return UserEcommerceResponse{
		ID:              u.ID,
		Email:           u.Email,
		Role:            u.Role,
		Verified:        u.Verified,
		TokenExpiredAt:  u.TokenExpiredAt,
		LastLogin:       u.LastLogin,
		LastLogout:      u.LastLogout,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
		DataUser:        FromDataUserEcommerce(&u.DataUser),
		KategoriHargaID: u.KategoriHargaID,
		GudangID:        u.GudangID,
	}
}

func FromUserEcommerceList(list []entity.UserEcommerce) []UserEcommerceResponse {
	out := make([]UserEcommerceResponse, 0, len(list))
	for i := range list {
		out = append(out, FromUserEcommerce(&list[i]))
	}
	return out
}

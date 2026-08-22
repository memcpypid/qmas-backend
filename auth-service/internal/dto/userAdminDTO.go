package dto

import (
	"auth-service/internal/entity"
	"time"

	"github.com/google/uuid"
)

type DataUserAdminResponse struct {
	UserDataID   uuid.UUID       `json:"user_data_id"`
	UserID       uuid.UUID       `json:"userId"`
	NamaDepan    string          `json:"nama_depan"`
	NamaBelakang string          `json:"nama_belakang"`
	NoWA         string          `json:"no_wa"`
	Alamat       string          `json:"alamat"`
	Daerah       DaerahResponse  `json:"daerah"`
	Wilayah      WilayahResponse `json:"wilayah"`
	DaerahID     uuid.UUID       `json:"daerah_id"`
	WilayahID    uuid.UUID       `json:"wilayah_id"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type UserAdminResponse struct {
	ID         uuid.UUID              `json:"id"`
	Email      string                 `json:"email"`
	Role       string                 `json:"role"`
	Verified   bool                   `json:"verified"`
	IsAdmin    bool                   `json:"is_admin"`
	LastLogin  *time.Time             `json:"last_login,omitempty"`
	LastLogout *time.Time             `json:"last_logout,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
	DataUser   DataUserAdminResponse  `json:"data_user"`
}

func FromDataUserAdmin(d *entity.DataUserAdmin) DataUserAdminResponse {
	return DataUserAdminResponse{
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
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

func FromUserAdmin(u *entity.UserAdmin) UserAdminResponse {
	return UserAdminResponse{
		ID:         u.ID,
		Email:      u.Email,
		Role:       u.Role,
		Verified:   u.Verified,
		IsAdmin:    u.IsAdmin,
		LastLogin:  u.LastLogin,
		LastLogout: u.LastLogout,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
		DataUser:   FromDataUserAdmin(&u.DataUser),
	}
}

func FromUserAdminList(list []entity.UserAdmin) []UserAdminResponse {
	out := make([]UserAdminResponse, 0, len(list))
	for i := range list {
		out = append(out, FromUserAdmin(&list[i]))
	}
	return out
}

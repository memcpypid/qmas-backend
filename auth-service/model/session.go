package model

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null"`
	RefreshToken string    `gorm:"not null"`         // kamu bisa simpan hash di sini untuk keamanan ekstra
	UserAgent    string    `gorm:"type:text"`        // new
	IP           string    `gorm:"type:varchar(45)"` // new, IPv6 compatible
	IsActive     bool      `gorm:"default:true"`     // new
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

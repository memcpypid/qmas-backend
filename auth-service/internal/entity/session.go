package entity

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null"`
	RefreshToken string    `gorm:"not null"`
	UserAgent    string    `gorm:"type:text"`
	IP           string    `gorm:"type:varchar(45)"`
	IsActive     bool      `gorm:"default:true"`
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

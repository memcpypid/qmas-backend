package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserEcommerce struct {
	ID                 uuid.UUID         `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	Email              string            `gorm:"unique" json:"email"`
	Password           string            `json:"-"`
	Role               string            `json:"role"`
	Verified           bool              `json:"verified"`
	VerificationToken  string            `gorm:"type:varchar(255);uniqueIndex" json:"-"`
	ResetPasswordToken string            `gorm:"type:varchar(255);uniqueIndex" json:"-"`
	TokenExpiredAt     *time.Time        `json:"token_expired_at,omitempty"`
	LastLogin          *time.Time        `json:"last_login,omitempty"`
	LastLogout         *time.Time        `json:"last_logout,omitempty"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	DeletedAt          gorm.DeletedAt    `gorm:"index" json:"-"`
	DataUser           DataUserEcommerce `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"data_user"`
}

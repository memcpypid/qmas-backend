package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PushSubscription struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	UserType  string    `gorm:"type:varchar(50);not null"`
	Endpoint  string    `gorm:"type:text;not null"`
	P256dh    string    `gorm:"type:text;not null"`
	Auth      string    `gorm:"type:text;not null"`
	IsActive  bool      `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type PushNotificationLog struct {
	ID               uuid.UUID  `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	SubscriptionID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	Title            string     `gorm:"type:text"`
	Body             string     `gorm:"type:text"`
	Status           string     `gorm:"type:varchar(50)"`
	ErrorMessage     string     `gorm:"type:text"`
	NotificationType string     `gorm:"type:varchar(50)"`
	RelatedID        *uuid.UUID `gorm:"type:uuid;index"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

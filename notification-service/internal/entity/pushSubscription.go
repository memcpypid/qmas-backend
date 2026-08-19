package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PushSubscription struct {
	ID        uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	UserType  string         `gorm:"type:varchar(50);not null" json:"user_type"`
	Endpoint  string         `gorm:"type:text;not null" json:"endpoint"`
	P256dh    string         `gorm:"type:text;not null" json:"-"`
	Auth      string         `gorm:"type:text;not null" json:"-"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type PushNotificationLog struct {
	ID               uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	SubscriptionID   uuid.UUID `gorm:"type:uuid;not null;index" json:"subscription_id"`
	Title            string    `gorm:"type:text" json:"title"`
	Body             string    `gorm:"type:text" json:"body"`
	Status           string    `gorm:"type:varchar(50)" json:"status"`
	ErrorMessage     string    `gorm:"type:text" json:"error_message,omitempty"`
	NotificationType string    `gorm:"type:varchar(50)" json:"notification_type"`
	RelatedID        *uuid.UUID `gorm:"type:uuid;index" json:"related_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

package entity

import "time"

// StokOperation is the idempotency ledger for inter-service stock mutations.
type StokOperation struct {
	OperationKey string `gorm:"primaryKey;type:varchar(180)"`
	Status       string `gorm:"type:varchar(30);not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

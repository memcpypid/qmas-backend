package repository

import (
	"notification-service/internal/entity"
	"notification-service/internal/service"

	"gorm.io/gorm"
)

type pushRepository struct{ db *gorm.DB }

func NewPushRepository(db *gorm.DB) service.PushRepository {
	return &pushRepository{db: db}
}

func (r *pushRepository) FindByUserID(userID string) ([]entity.PushSubscription, error) {
	var list []entity.PushSubscription
	err := r.db.Where("user_id = ? AND is_active = true", userID).Find(&list).Error
	return list, err
}

func (r *pushRepository) FindByEndpoint(userID, endpoint string) (*entity.PushSubscription, error) {
	var s entity.PushSubscription
	err := r.db.First(&s, "user_id = ? AND endpoint = ?", userID, endpoint).Error
	return &s, err
}

func (r *pushRepository) Create(s *entity.PushSubscription) error {
	return r.db.Create(s).Error
}

func (r *pushRepository) DeactivateByEndpoint(userID, endpoint string) error {
	return r.db.Model(&entity.PushSubscription{}).
		Where("user_id = ? AND endpoint = ?", userID, endpoint).
		Update("is_active", false).Error
}

func (r *pushRepository) DeactivateAllByUserID(userID string) error {
	return r.db.Model(&entity.PushSubscription{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error
}

func (r *pushRepository) SaveLog(l *entity.PushNotificationLog) error {
	return r.db.Create(l).Error
}

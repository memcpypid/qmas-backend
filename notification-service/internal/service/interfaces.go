package service

import "notification-service/internal/entity"

type PushRepository interface {
	FindByUserID(userID string) ([]entity.PushSubscription, error)
	FindByEndpoint(userID, endpoint string) (*entity.PushSubscription, error)
	Create(s *entity.PushSubscription) error
	DeactivateByEndpoint(userID, endpoint string) error
	DeactivateAllByUserID(userID string) error
	SaveLog(l *entity.PushNotificationLog) error
}

type NotificationService interface {
	GetVAPIDPublicKey() string
	Subscribe(userID, userType, endpoint, p256dh, auth string) error
	Unsubscribe(userID, endpoint string) error
	UnsubscribeAll(userID string) error
	SendToUser(params SendToUserParams) error
}

type SendToUserParams struct {
	UserID           string
	UserType         string
	Title            string
	Body             string
	NotificationType string
	Data             map[string]string
}

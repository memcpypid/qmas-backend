package service

import (
	"encoding/json"
	"notification-service/internal/config"
	"notification-service/internal/entity"
	"os"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"
)

type notificationService struct{ repo PushRepository }

func NewNotificationService(repo PushRepository) NotificationService {
	return &notificationService{repo: repo}
}

func (s *notificationService) GetVAPIDPublicKey() string {
	return config.VAPIDPublicKey
}

func (s *notificationService) Subscribe(userID, userType, endpoint, p256dh, auth string) error {
	uid, _ := uuid.Parse(userID)
	// Cek jika sudah ada, reaktivasi
	existing, err := s.repo.FindByEndpoint(userID, endpoint)
	if err == nil {
		existing.IsActive = true
		existing.P256dh = p256dh
		existing.Auth = auth
		existing.UserType = userType
		return config.DB.Save(existing).Error
	}
	sub := &entity.PushSubscription{
		ID:       uuid.New(),
		UserID:   uid,
		UserType: userType,
		Endpoint: endpoint,
		P256dh:   p256dh,
		Auth:     auth,
		IsActive: true,
	}
	return s.repo.Create(sub)
}

func (s *notificationService) Unsubscribe(userID, endpoint string) error {
	return s.repo.DeactivateByEndpoint(userID, endpoint)
}

func (s *notificationService) UnsubscribeAll(userID string) error {
	return s.repo.DeactivateAllByUserID(userID)
}

func (s *notificationService) SendToUser(params SendToUserParams) error {
	subs, err := s.repo.FindByUserID(params.UserID)
	if err != nil {
		return err
	}

	payload := map[string]interface{}{
		"title": params.Title,
		"body":  params.Body,
		"data":  params.Data,
	}
	payloadBytes, _ := json.Marshal(payload)

	for _, sub := range subs {
		wsSub := &webpush.Subscription{
			Endpoint: sub.Endpoint,
			Keys: webpush.Keys{
				Auth:   sub.Auth,
				P256dh: sub.P256dh,
			},
		}
		status := "sent"
		errMsg := ""
		_, sendErr := webpush.SendNotification(payloadBytes, wsSub, &webpush.Options{
			Subscriber:      "mailto:" + os.Getenv("VAPID_SUBSCRIBER"),
			VAPIDPublicKey:  config.VAPIDPublicKey,
			VAPIDPrivateKey: config.VAPIDPrivateKey,
			TTL:             30,
			Urgency:         webpush.UrgencyNormal,
		})
		if sendErr != nil {
			status = "failed"
			errMsg = sendErr.Error()
		}
		s.repo.SaveLog(&entity.PushNotificationLog{
			ID:               uuid.New(),
			SubscriptionID:   sub.ID,
			Title:            params.Title,
			Body:             params.Body,
			Status:           status,
			ErrorMessage:     errMsg,
			NotificationType: params.NotificationType,
		})
	}
	return nil
}

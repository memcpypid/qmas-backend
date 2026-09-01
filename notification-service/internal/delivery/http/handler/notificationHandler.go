package handler

import (
	"net/http"
	"notification-service/internal/service"
	"notification-service/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type NotificationHandler struct {
	svc    service.NotificationService
	logger *zap.Logger
}

func NewNotificationHandler(svc service.NotificationService, logger *zap.Logger) *NotificationHandler {
	return &NotificationHandler{svc: svc, logger: logger}
}

func (h *NotificationHandler) GetVAPIDPublicKey(c *gin.Context) {
	response.Success(c, http.StatusOK, "OK", gin.H{"vapid_public_key": h.svc.GetVAPIDPublicKey()})
}

func (h *NotificationHandler) Subscribe(c *gin.Context) {
	userID, _ := c.Get("userID")
	userType := c.DefaultQuery("type", "ecommerce")

	var req struct {
		Subscription struct {
			Endpoint string `json:"endpoint" binding:"required"`
			Keys     struct {
				P256dh string `json:"p256dh" binding:"required"`
				Auth   string `json:"auth" binding:"required"`
			} `json:"keys" binding:"required"`
		} `json:"subscription" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.Subscribe(
		userID.(string), userType,
		req.Subscription.Endpoint,
		req.Subscription.Keys.P256dh,
		req.Subscription.Keys.Auth,
	); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal subscribe", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil subscribe push notification!", nil)
}

func (h *NotificationHandler) Unsubscribe(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		Endpoint string `json:"endpoint" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.Unsubscribe(userID.(string), req.Endpoint); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal unsubscribe", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil unsubscribe!", nil)
}

func (h *NotificationHandler) UnsubscribeAll(c *gin.Context) {
	userID, _ := c.Get("userID")
	if err := h.svc.UnsubscribeAll(userID.(string)); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal unsubscribe semua", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil unsubscribe dari semua notifikasi!", nil)
}

func (h *NotificationHandler) TestNotification(c *gin.Context) {
	userID, _ := c.Get("userID")
	userType := c.DefaultQuery("type", "ecommerce")
	if err := h.svc.SendToUser(service.SendToUserParams{
		UserID:           userID.(string),
		UserType:         userType,
		Title:            "Test Notification",
		Body:             "Ini adalah notifikasi test",
		NotificationType: "test",
		Data:             map[string]string{"action": "test"},
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal kirim notifikasi", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Test notification dikirim!", nil)
}

// InternalSendNotification - mirror gRPC SendToUser untuk komunikasi HTTP antar service
// POST /internal/notification/send
func (h *NotificationHandler) InternalSendNotification(c *gin.Context) {
	var req struct {
		UserID           string `json:"user_id" binding:"required"`
		UserType         string `json:"user_type"`
		Title            string `json:"title" binding:"required"`
		Body             string `json:"body" binding:"required"`
		NotificationType string `json:"notification_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if req.UserType == "" {
		req.UserType = "ecommerce"
	}
	if err := h.svc.SendToUser(service.SendToUserParams{
		UserID:           req.UserID,
		UserType:         req.UserType,
		Title:            req.Title,
		Body:             req.Body,
		NotificationType: req.NotificationType,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Notifikasi berhasil dikirim"})
}

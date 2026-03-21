package http

import (
	"net/http"

	"github.com/fi/uber-clone/notification-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	sendOTPUC             *usecase.SendOTPUseCase
	sendNotificationUC    *usecase.SendNotificationUseCase
	sendTripNotificationUC *usecase.SendTripNotificationUseCase
	sendEmailUC           *usecase.SendEmailUseCase
	sendPushUC            *usecase.SendPushNotificationUseCase
	broadcastUC           *usecase.BroadcastUseCase
}

func NewNotificationHandler(
	sendOTP *usecase.SendOTPUseCase,
	sendNotification *usecase.SendNotificationUseCase,
	sendTripNotification *usecase.SendTripNotificationUseCase,
	sendEmail *usecase.SendEmailUseCase,
	sendPush *usecase.SendPushNotificationUseCase,
	broadcast *usecase.BroadcastUseCase,
) *NotificationHandler {
	return &NotificationHandler{
		sendOTPUC:              sendOTP,
		sendNotificationUC:     sendNotification,
		sendTripNotificationUC: sendTripNotification,
		sendEmailUC:            sendEmail,
		sendPushUC:             sendPush,
		broadcastUC:            broadcast,
	}
}

func (h *NotificationHandler) SendOTP(c *gin.Context) {
	var req usecase.SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendOTPUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var req usecase.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendNotificationUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) SendTripNotification(c *gin.Context) {
	var req usecase.SendTripNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendTripNotificationUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) SendEmail(c *gin.Context) {
	var req usecase.SendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendEmailUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) SendPushNotification(c *gin.Context) {
	var req usecase.SendPushNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendPushUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) Broadcast(c *gin.Context) {
	var req usecase.BroadcastRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.broadcastUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
package entity

import (
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	NotificationTypeSMS   NotificationType = "sms"
	NotificationTypeEmail NotificationType = "email"
	NotificationTypePush  NotificationType = "push"
)

type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"
	NotificationStatusSent    NotificationStatus = "sent"
	NotificationStatusFailed  NotificationStatus = "failed"
)

type Notification struct {
	ID          uuid.UUID          `json:"id"`
	UserID     uuid.UUID          `json:"user_id"`
	Type       NotificationType   `json:"type"`
	Status     NotificationStatus `json:"status"`
	Recipient   string            `json:"recipient"`
	Subject     string            `json:"subject"`
	Body        string            `json:"body"`
	Metadata    map[string]string `json:"metadata"`
	CreatedAt   time.Time         `json:"created_at"`
	SentAt      *time.Time        `json:"sent_at,omitempty"`
}

func NewNotification(userID uuid.UUID, notificationType NotificationType, recipient, subject, body string) *Notification {
	return &Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      notificationType,
		Status:    NotificationStatusPending,
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
		Metadata:  make(map[string]string),
		CreatedAt: time.Now(),
	}
}

type TemplateType string

const (
	TemplateTypeOTP           TemplateType = "otp"
	TemplateTypeTripConfirmed TemplateType = "trip_confirmed"
	TemplateTypeDriverArrived TemplateType = "driver_arrived"
	TemplateTypeTripCompleted TemplateType = "trip_completed"
	TemplateTypePaymentReceived TemplateType = "payment_received"
)

type MessageTemplate struct {
	Type    TemplateType `json:"type"`
	Subject string       `json:"subject"`
	Body    string       `json:"body"`
}
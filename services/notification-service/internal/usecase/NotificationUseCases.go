package usecase

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

type SendNotificationRequest struct {
	UserID    string `json:"user_id"`
	Type      string `json:"type"`
	Recipient  string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type SendNotificationResponse struct {
	NotificationID string `json:"notification_id"`
	Status        string `json:"status"`
}

type SendNotificationUseCase struct{}

func NewSendNotificationUseCase() *SendNotificationUseCase {
	return &SendNotificationUseCase{}
}

func (uc *SendNotificationUseCase) Execute(req SendNotificationRequest) (*SendNotificationResponse, error) {
	notificationID := uuid.New().String()

	log.Printf("[DEV MODE] Sending notification:")
	log.Printf("  Type: %s", req.Type)
	log.Printf("  Recipient: %s", req.Recipient)
	log.Printf("  Subject: %s", req.Subject)
	log.Printf("  Body: %s", req.Body)

	return &SendNotificationResponse{
		NotificationID: notificationID,
		Status:         "sent",
	}, nil
}

type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number"`
	Code        string `json:"code"`
}

type SendOTPResponse struct {
	Status    string `json:"status"`
	MessageID string `json:"message_id"`
}

type SendOTPUseCase struct{}

func NewSendOTPUseCase() *SendOTPUseCase {
	return &SendOTPUseCase{}
}

func (uc *SendOTPUseCase) Execute(req SendOTPRequest) (*SendOTPResponse, error) {
	log.Printf("[DEV MODE] Sending OTP:")
	log.Printf("  Phone: %s", req.PhoneNumber)
	log.Printf("  Code: %s", req.Code)

	return &SendOTPResponse{
		Status:    "sent",
		MessageID: uuid.New().String(),
	}, nil
}

type SendTripNotificationRequest struct {
	UserID      string `json:"user_id"`
	DriverName string `json:"driver_name"`
	VehicleInfo string `json:"vehicle_info"`
	ETA        int    `json:"eta_minutes"`
	Type       string `json:"type"`
}

type SendTripNotificationResponse struct {
	Status string `json:"status"`
}

type SendTripNotificationUseCase struct{}

func NewSendTripNotificationUseCase() *SendTripNotificationUseCase {
	return &SendTripNotificationUseCase{}
}

func (uc *SendTripNotificationUseCase) Execute(req SendTripNotificationRequest) (*SendTripNotificationResponse, error) {
	templates := map[string]struct {
		Subject string
		Body    string
	}{
		"confirmed": {
			Subject: "Trip Confirmed",
			Body:    fmt.Sprintf("Your trip with %s (%s) has been confirmed. ETA: %d minutes.", req.DriverName, req.VehicleInfo, req.ETA),
		},
		"arrived": {
			Subject: "Driver Arrived",
			Body:    fmt.Sprintf("%s has arrived in %s. Ready for pickup!", req.DriverName, req.VehicleInfo),
		},
		"completed": {
			Subject: "Trip Completed",
			Body:    fmt.Sprintf("Your trip with %s has been completed. Thank you for riding with us!", req.DriverName),
		},
	}

	template, ok := templates[req.Type]
	if !ok {
		template = templates["confirmed"]
	}

	log.Printf("[DEV MODE] Sending trip notification:")
	log.Printf("  Type: %s", req.Type)
	log.Printf("  Subject: %s", template.Subject)
	log.Printf("  Body: %s", template.Body)

	return &SendTripNotificationResponse{
		Status: "sent",
	}, nil
}

type SendEmailRequest struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type SendEmailResponse struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}

type SendEmailUseCase struct{}

func NewSendEmailUseCase() *SendEmailUseCase {
	return &SendEmailUseCase{}
}

func (uc *SendEmailUseCase) Execute(req SendEmailRequest) (*SendEmailResponse, error) {
	log.Printf("[DEV MODE] Sending email:")
	log.Printf("  To: %s", req.To)
	log.Printf("  Subject: %s", req.Subject)
	log.Printf("  Body: %s", req.Body)

	return &SendEmailResponse{
		MessageID: uuid.New().String(),
		Status:    "sent",
	}, nil
}

type SendPushNotificationRequest struct {
	UserID  string            `json:"user_id"`
	Title   string            `json:"title"`
	Message string            `json:"message"`
	Data    map[string]string `json:"data"`
}

type SendPushNotificationResponse struct {
	MessageID string `json:"message_id"`
	Status   string `json:"status"`
}

type SendPushNotificationUseCase struct{}

func NewSendPushNotificationUseCase() *SendPushNotificationUseCase {
	return &SendPushNotificationUseCase{}
}

func (uc *SendPushNotificationUseCase) Execute(req SendPushNotificationRequest) (*SendPushNotificationResponse, error) {
	log.Printf("[DEV MODE] Sending push notification:")
	log.Printf("  UserID: %s", req.UserID)
	log.Printf("  Title: %s", req.Title)
	log.Printf("  Message: %s", req.Message)

	return &SendPushNotificationResponse{
		MessageID: uuid.New().String(),
		Status:   "sent",
	}, nil
}

type BroadcastRequest struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`
	UserIDs []string `json:"user_ids"`
}

type BroadcastResponse struct {
	SentCount int    `json:"sent_count"`
	Status   string `json:"status"`
}

type BroadcastUseCase struct{}

func NewBroadcastUseCase() *BroadcastUseCase {
	return &BroadcastUseCase{}
}

func (uc *BroadcastUseCase) Execute(req BroadcastRequest) (*BroadcastResponse, error) {
	log.Printf("[DEV MODE] Broadcasting notification:")
	log.Printf("  Type: %s", req.Type)
	log.Printf("  Title: %s", req.Title)
	log.Printf("  Message: %s", req.Message)
	log.Printf("  Recipients: %d", len(req.UserIDs))

	return &BroadcastResponse{
		SentCount: len(req.UserIDs),
		Status:   "sent",
	}, nil
}

func getCurrentTime() time.Time {
	return time.Now()
}
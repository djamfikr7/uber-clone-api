package entity

import (
	"time"

	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted   UserStatus = "deleted"
)

type User struct {
	ID                uuid.UUID  `json:"id"`
	PhoneNumber       string     `json:"phone_number"`
	Email             string     `json:"email"`
	PasswordHash      string     `json:"-"`
	FullName          string     `json:"full_name"`
	ProfilePictureURL string     `json:"profile_picture_url"`
	PreferredLanguage string     `json:"preferred_language"`
	PreferredCurrency string     `json:"preferred_currency"`
	NotificationEnabled bool     `json:"notification_enabled"`
	MarketingConsent   bool      `json:"marketing_consent"`
	Status            UserStatus `json:"status"`
	EmailVerified      bool      `json:"email_verified"`
	PhoneVerified      bool      `json:"phone_verified"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}

func NewUser(phoneNumber, fullName string) *User {
	now := time.Now()
	return &User{
		ID:                uuid.New(),
		PhoneNumber:       phoneNumber,
		FullName:          fullName,
		PreferredLanguage: "en",
		PreferredCurrency: "USD",
		NotificationEnabled: true,
		Status:            UserStatusActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

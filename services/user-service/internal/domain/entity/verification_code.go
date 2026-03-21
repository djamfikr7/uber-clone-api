package entity

import (
	"time"

	"github.com/google/uuid"
)

type VerificationCode struct {
	ID          uuid.UUID
	UserID      *uuid.UUID
	PhoneNumber string
	Email       string
	Code        string
	Type        string
	Attempts    int
	ExpiresAt   time.Time
	VerifiedAt  *time.Time
	CreatedAt   time.Time
}

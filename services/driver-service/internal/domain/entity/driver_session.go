package entity

import (
	"time"

	"github.com/google/uuid"
)

type DriverSession struct {
	ID               uuid.UUID `json:"id"`
	DriverID         uuid.UUID `json:"driver_id"`
	RefreshTokenHash string    `json:"refresh_token_hash"`
	ExpiresAt        time.Time `json:"expires_at"`
	CreatedAt        time.Time `json:"created_at"`
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
}
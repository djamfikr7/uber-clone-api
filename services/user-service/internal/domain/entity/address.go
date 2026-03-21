package entity

import (
	"time"

	"github.com/google/uuid"
)

type Address struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	Label        string     `json:"label"`
	Street       string     `json:"street"`
	City         string     `json:"city"`
	State        string     `json:"state"`
	PostalCode   string     `json:"postal_code"`
	Country      string     `json:"country"`
	Latitude     float64    `json:"latitude"`
	Longitude    float64    `json:"longitude"`
	IsDefault    bool       `json:"is_default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func NewAddress(userID uuid.UUID, label, street, city, state, postalCode, country string, lat, lng float64) *Address {
	now := time.Now()
	return &Address{
		ID:         uuid.New(),
		UserID:     userID,
		Label:      label,
		Street:     street,
		City:       city,
		State:      state,
		PostalCode: postalCode,
		Country:    country,
		Latitude:   lat,
		Longitude:  lng,
		IsDefault:  false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}
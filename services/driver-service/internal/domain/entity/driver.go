package entity

import (
	"time"

	"github.com/google/uuid"
)

type DriverStatus string

const (
	DriverStatusPending   DriverStatus = "pending"
	DriverStatusApproved  DriverStatus = "approved"
	DriverStatusRejected  DriverStatus = "rejected"
	DriverStatusSuspended DriverStatus = "suspended"
	DriverStatusOffline   DriverStatus = "offline"
	DriverStatusOnline    DriverStatus = "online"
)

type Driver struct {
	ID            uuid.UUID    `json:"id"`
	UserID        uuid.UUID    `json:"user_id"`
	Email         string       `json:"email"`
	FullName      string       `json:"full_name"`
	PhoneNumber   string       `json:"phone_number"`
	LicenseNumber string       `json:"license_number"`
	Rating        float64      `json:"rating"`
	TotalRides    int          `json:"total_rides"`
	AcceptanceRate float64     `json:"acceptance_rate"`
	Status        DriverStatus `json:"status"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

func NewDriver(userID uuid.UUID, email, fullName, phoneNumber string) *Driver {
	now := time.Now()
	return &Driver{
		ID:            uuid.New(),
		UserID:        userID,
		Email:         email,
		FullName:      fullName,
		PhoneNumber:   phoneNumber,
		Rating:        5.0,
		TotalRides:    0,
		AcceptanceRate: 1.0,
		Status:        DriverStatusPending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

type VerificationStatus struct {
	DriverID        uuid.UUID `json:"driver_id"`
	LicenseVerified bool      `json:"license_verified"`
	IdentityVerified bool     `json:"identity_verified"`
	BackgroundChecked bool    `json:"background_checked"`
	VehicleVerified  bool      `json:"vehicle_verified"`
	OverallStatus    string   `json:"overall_status"`
}
package entity

import (
	"time"

	"github.com/google/uuid"
)

type TripStatus string

const (
	TripStatusRequested  TripStatus = "requested"
	TripStatusConfirmed  TripStatus = "confirmed"
	TripStatusArrived    TripStatus = "arrived"
	TripStatusStarted    TripStatus = "started"
	TripStatusCompleted  TripStatus = "completed"
	TripStatusCancelled  TripStatus = "cancelled"
)

type Trip struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	DriverID       uuid.UUID  `json:"driver_id"`
	VehicleID      uuid.UUID  `json:"vehicle_id"`
	PickupAddress  string     `json:"pickup_address"`
	PickupLat      float64    `json:"pickup_lat"`
	PickupLng      float64    `json:"pickup_lng"`
	DropoffAddress string     `json:"dropoff_address"`
	DropoffLat     float64    `json:"dropoff_lat"`
	DropoffLng     float64    `json:"dropoff_lng"`
	VehicleType    string     `json:"vehicle_type"`
	Status         TripStatus `json:"status"`
	EstimatedFare  float64    `json:"estimated_fare"`
	FinalFare      float64    `json:"final_fare"`
	DistanceKm     float64    `json:"distance_km"`
	DurationMinutes int       `json:"duration_minutes"`
	OTP            string     `json:"otp"`
	RequestedAt    time.Time  `json:"requested_at"`
	ConfirmedAt    *time.Time `json:"confirmed_at,omitempty"`
	ArrivedAt      *time.Time `json:"arrived_at,omitempty"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	CancelReason   string     `json:"cancel_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func NewTrip(userID uuid.UUID, pickupAddress string, pickupLat, pickupLng float64, dropoffAddress string, dropoffLat, dropoffLng float64, vehicleType string, estimatedFare float64) *Trip {
	now := time.Now()
	return &Trip{
		ID:             uuid.New(),
		UserID:         userID,
		PickupAddress:  pickupAddress,
		PickupLat:      pickupLat,
		PickupLng:      pickupLng,
		DropoffAddress: dropoffAddress,
		DropoffLat:     dropoffLat,
		DropoffLng:     dropoffLng,
		VehicleType:    vehicleType,
		Status:         TripStatusRequested,
		EstimatedFare:  estimatedFare,
		FinalFare:      0,
		OTP:            generateOTP(),
		RequestedAt:    now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func generateOTP() string {
	return "123456"
}

func (t *Trip) CanTransitionTo(next TripStatus) bool {
	transitions := map[TripStatus][]TripStatus{
		TripStatusRequested: {TripStatusConfirmed, TripStatusCancelled},
		TripStatusConfirmed: {TripStatusArrived, TripStatusCancelled},
		TripStatusArrived:   {TripStatusStarted, TripStatusCancelled},
		TripStatusStarted:   {TripStatusCompleted},
		TripStatusCompleted: {},
		TripStatusCancelled: {},
	}

	allowed, exists := transitions[t.Status]
	if !exists {
		return false
	}

	for _, s := range allowed {
		if s == next {
			return true
		}
	}
	return false
}
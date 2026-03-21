package entity

import (
	"time"

	"github.com/google/uuid"
)

type Location struct {
	DriverID  uuid.UUID `json:"driver_id"`
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Heading   float64  `json:"heading"`
	Speed     float64  `json:"speed"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DriverLocation struct {
	DriverID    uuid.UUID `json:"driver_id"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	Distance    float64  `json:"distance"`
	VehicleType string   `json:"vehicle_type"`
	Rating      float64  `json:"rating"`
}
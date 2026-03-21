package entity

import (
	"time"

	"github.com/google/uuid"
)

type VehicleType string

const (
	VehicleTypeEconomy VehicleType = "economy"
	VehicleTypeComfort VehicleType = "comfort"
	VehicleTypePremium VehicleType = "premium"
	VehicleTypeXL      VehicleType = "xl"
)

type Vehicle struct {
	ID            uuid.UUID   `json:"id"`
	DriverID      uuid.UUID   `json:"driver_id"`
	Make          string      `json:"make"`
	Model         string      `json:"model"`
	Year          int         `json:"year"`
	LicensePlate  string      `json:"license_plate"`
	Color         string      `json:"color"`
	Type          VehicleType `json:"type"`
	IsPrimary     bool        `json:"is_primary"`
	Capacity      int         `json:"capacity"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

func NewVehicle(driverID uuid.UUID, make, model, licensePlate, color string, vehicleType VehicleType, year, capacity int) *Vehicle {
	now := time.Now()
	return &Vehicle{
		ID:           uuid.New(),
		DriverID:     driverID,
		Make:         make,
		Model:        model,
		Year:         year,
		LicensePlate: licensePlate,
		Color:        color,
		Type:         vehicleType,
		Capacity:     capacity,
		IsPrimary:    false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
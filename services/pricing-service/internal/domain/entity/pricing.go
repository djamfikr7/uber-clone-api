package entity

import (
	"time"
)

type VehicleType string

const (
	VehicleTypeEconomy VehicleType = "economy"
	VehicleTypeComfort VehicleType = "comfort"
	VehicleTypePremium VehicleType = "premium"
	VehicleTypeXL      VehicleType = "xl"
)

type PricingTier struct {
	BaseFare       float64
	PerKmRate      float64
	PerMinuteRate  float64
	MinimumFare    float64
	BookingFee     float64
	CancellationFee float64
}

var DefaultPricingTiers = map[VehicleType]PricingTier{
	VehicleTypeEconomy: {
		BaseFare:       2.50,
		PerKmRate:      1.20,
		PerMinuteRate:  0.20,
		MinimumFare:    5.00,
		BookingFee:     1.50,
		CancellationFee: 5.00,
	},
	VehicleTypeComfort: {
		BaseFare:       4.00,
		PerKmRate:      1.80,
		PerMinuteRate:  0.30,
		MinimumFare:    8.00,
		BookingFee:     2.00,
		CancellationFee: 7.00,
	},
	VehicleTypePremium: {
		BaseFare:       6.00,
		PerKmRate:      2.50,
		PerMinuteRate:  0.45,
		MinimumFare:    12.00,
		BookingFee:     3.00,
		CancellationFee: 10.00,
	},
	VehicleTypeXL: {
		BaseFare:       5.00,
		PerKmRate:      2.20,
		PerMinuteRate:  0.35,
		MinimumFare:    10.00,
		BookingFee:     2.50,
		CancellationFee: 8.00,
	},
}

type SurgePricing struct {
	ID        string    `json:"id"`
	ZoneID    string    `json:"zone_id"`
	Multiplier float64   `json:"multiplier"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Active    bool      `json:"active"`
}

type FareEstimate struct {
	VehicleType     string  `json:"vehicle_type"`
	EstimatedDistance float64 `json:"estimated_distance_km"`
	EstimatedDuration int    `json:"estimated_duration_minutes"`
	BaseFare        float64 `json:"base_fare"`
	DistanceFare    float64 `json:"distance_fare"`
	TimeFare        float64 `json:"time_fare"`
	BookingFee       float64 `json:"booking_fee"`
	SurgeMultiplier  float64 `json:"surge_multiplier"`
	EstimatedTotal   float64 `json:"estimated_total"`
}
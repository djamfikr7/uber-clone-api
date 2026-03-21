package usecase

import (
	"math"

	"github.com/fi/uber-clone/pricing-service/internal/domain/entity"
)

type CalculateFareRequest struct {
	VehicleType      string  `json:"vehicle_type"`
	DistanceKm      float64 `json:"distance_km"`
	DurationMinutes int     `json:"duration_minutes"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
}

type CalculateFareResponse struct {
	VehicleType     string  `json:"vehicle_type"`
	DistanceKm      float64 `json:"distance_km"`
	DurationMinutes int     `json:"duration_minutes"`
	BaseFare        float64 `json:"base_fare"`
	DistanceFare    float64 `json:"distance_fare"`
	TimeFare        float64 `json:"time_fare"`
	BookingFee       float64 `json:"booking_fee"`
	SurgeMultiplier  float64 `json:"surge_multiplier"`
	Subtotal        float64 `json:"subtotal"`
	Total           float64 `json:"total"`
}

type CalculateFareUseCase struct{}

func NewCalculateFareUseCase() *CalculateFareUseCase {
	return &CalculateFareUseCase{}
}

func (uc *CalculateFareUseCase) Execute(req CalculateFareRequest) (*CalculateFareResponse, error) {
	vehicleType := entity.VehicleType(req.VehicleType)
	if vehicleType == "" {
		vehicleType = entity.VehicleTypeEconomy
	}

	tier, exists := entity.DefaultPricingTiers[vehicleType]
	if !exists {
		tier = entity.DefaultPricingTiers[entity.VehicleTypeEconomy]
	}

	surgeMultiplier := req.SurgeMultiplier
	if surgeMultiplier <= 0 {
		surgeMultiplier = 1.0
	}

	distanceFare := req.DistanceKm * tier.PerKmRate
	timeFare := float64(req.DurationMinutes) * tier.PerMinuteRate

	subtotal := tier.BaseFare + distanceFare + timeFare + tier.BookingFee

	if subtotal < tier.MinimumFare {
		subtotal = tier.MinimumFare
	}

	total := subtotal * surgeMultiplier

	return &CalculateFareResponse{
		VehicleType:     string(vehicleType),
		DistanceKm:      req.DistanceKm,
		DurationMinutes: req.DurationMinutes,
		BaseFare:        tier.BaseFare,
		DistanceFare:    math.Round(distanceFare*100) / 100,
		TimeFare:        math.Round(timeFare*100) / 100,
		BookingFee:       tier.BookingFee,
		SurgeMultiplier: surgeMultiplier,
		Subtotal:        math.Round(subtotal*100) / 100,
		Total:           math.Round(total*100) / 100,
	}, nil
}

type GetEstimateRequest struct {
	VehicleType      string  `json:"vehicle_type"`
	PickupLat        float64 `json:"pickup_lat"`
	PickupLng        float64 `json:"pickup_lng"`
	DropoffLat       float64 `json:"dropoff_lat"`
	DropoffLng       float64 `json:"dropoff_lng"`
}

type GetEstimateResponse struct {
	*CalculateFareResponse
	EstimatedDistanceKm float64 `json:"estimated_distance_km"`
	EstimatedDurationMin int    `json:"estimated_duration_minutes"`
}

type GetEstimateUseCase struct {
	calculateFareUC *CalculateFareUseCase
}

func NewGetEstimateUseCase() *GetEstimateUseCase {
	return &GetEstimateUseCase{
		calculateFareUC: NewCalculateFareUseCase(),
	}
}

func (uc *GetEstimateUseCase) Execute(req GetEstimateRequest) (*GetEstimateResponse, error) {
	distance := haversineDistance(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)

	durationMinutes := int(distance / 30 * 60)

	fareResponse, err := uc.calculateFareUC.Execute(CalculateFareRequest{
		VehicleType:      req.VehicleType,
		DistanceKm:      distance,
		DurationMinutes: durationMinutes,
		SurgeMultiplier: 1.0,
	})
	if err != nil {
		return nil, err
	}

	return &GetEstimateResponse{
		CalculateFareResponse: fareResponse,
		EstimatedDistanceKm:    math.Round(distance*100) / 100,
		EstimatedDurationMin:    durationMinutes,
	}, nil
}

func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

type GetSurgeMultiplierUseCase struct{}

func NewGetSurgeMultiplierUseCase() *GetSurgeMultiplierUseCase {
	return &GetSurgeMultiplierUseCase{}
}

func (uc *GetSurgeMultiplierUseCase) Execute(zoneID string) float64 {
	return 1.0
}

type ApplySurgePricingUseCase struct{}

func NewApplySurgePricingUseCase() *ApplySurgePricingUseCase {
	return &ApplySurgePricingUseCase{}
}

func (uc *ApplySurgePricingUseCase) Execute(baseFare float64, surgeMultiplier float64) float64 {
	return math.Round(baseFare*surgeMultiplier*100) / 100
}
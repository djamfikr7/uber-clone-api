package usecase

import (
	"fmt"
	"math"

	"github.com/fi/uber-clone/map-service/internal/domain/entity"
)

type GeocodeRequest struct {
	Address string `json:"address"`
}

type GeocodeResponse struct {
	Results []entity.GeocodingResult `json:"results"`
}

type GeocodeUseCase struct{}

func NewGeocodeUseCase() *GeocodeUseCase {
	return &GeocodeUseCase{}
}

func (uc *GeocodeUseCase) Execute(req GeocodeRequest) (*GeocodeResponse, error) {
	offset := float64(len(req.Address)%100) / 1000
	result := entity.GeocodingResult{
		Address:    req.Address,
		Latitude:   37.7749 + offset,
		Longitude:  -122.4194 + offset,
		City:       "San Francisco",
		State:      "CA",
		Country:    "USA",
		PostalCode: "94102",
	}

	return &GeocodeResponse{
		Results: []entity.GeocodingResult{result},
	}, nil
}

type ReverseGeocodeRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ReverseGeocodeResponse struct {
	Results []entity.GeocodingResult `json:"results"`
}

type ReverseGeocodeUseCase struct{}

func NewReverseGeocodeUseCase() *ReverseGeocodeUseCase {
	return &ReverseGeocodeUseCase{}
}

func (uc *ReverseGeocodeUseCase) Execute(req ReverseGeocodeRequest) (*ReverseGeocodeResponse, error) {
	result := entity.GeocodingResult{
		Address:    fmt.Sprintf("%.4f, %.4f", req.Latitude, req.Longitude),
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		City:       "San Francisco",
		State:      "CA",
		Country:    "USA",
		PostalCode: "94102",
	}

	return &ReverseGeocodeResponse{
		Results: []entity.GeocodingResult{result},
	}, nil
}

type CalculateRouteRequest struct {
	OriginLat      float64 `json:"origin_lat"`
	OriginLng      float64 `json:"origin_lng"`
	DestinationLat float64 `json:"destination_lat"`
	DestinationLng float64 `json:"destination_lng"`
}

type CalculateRouteResponse struct {
	Route *entity.Route `json:"route"`
}

type CalculateRouteUseCase struct{}

func NewCalculateRouteUseCase() *CalculateRouteUseCase {
	return &CalculateRouteUseCase{}
}

func (uc *CalculateRouteUseCase) Execute(req CalculateRouteRequest) (*CalculateRouteResponse, error) {
	distance := haversineDistance(req.OriginLat, req.OriginLng, req.DestinationLat, req.DestinationLng)

	avgSpeedKmh := 40.0
	durationMinutes := int((distance / avgSpeedKmh) * 60)

	route := &entity.Route{
		DistanceKm:      distance,
		DurationMinutes: durationMinutes,
		Polyline:        generatePolyline(req.OriginLat, req.OriginLng, req.DestinationLat, req.DestinationLng),
		Steps: []entity.RouteStep{
			{
				Instruction: "Head north on main street",
				DistanceKm:  distance * 0.3,
				DurationMin: int(float64(durationMinutes) * 0.3),
			},
			{
				Instruction: "Turn right onto Oak Avenue",
				DistanceKm:  distance * 0.4,
				DurationMin: int(float64(durationMinutes) * 0.4),
			},
			{
				Instruction: "Turn left onto Pine Street",
				DistanceKm:  distance * 0.3,
				DurationMin: int(float64(durationMinutes) * 0.3),
			},
		},
	}

	return &CalculateRouteResponse{
		Route: route,
	}, nil
}

type GetDistanceMatrixRequest struct {
	Origins      []entity.Location `json:"origins"`
	Destinations []entity.Location `json:"destinations"`
}

type GetDistanceMatrixResponse struct {
	Matrix *entity.DistanceMatrix `json:"matrix"`
}

type GetDistanceMatrixUseCase struct{}

func NewGetDistanceMatrixUseCase() *GetDistanceMatrixUseCase {
	return &GetDistanceMatrixUseCase{}
}

func (uc *GetDistanceMatrixUseCase) Execute(req GetDistanceMatrixRequest) (*GetDistanceMatrixResponse, error) {
	n := len(req.Origins)
	m := len(req.Destinations)

	distances := make([][]float64, n)
	durations := make([][]int, n)

	for i := 0; i < n; i++ {
		distances[i] = make([]float64, m)
		durations[i] = make([]int, m)
		for j := 0; j < m; j++ {
			dist := haversineDistance(
				req.Origins[i].Latitude, req.Origins[i].Longitude,
				req.Destinations[j].Latitude, req.Destinations[j].Longitude,
			)
			distances[i][j] = dist
			durations[i][j] = int((dist / 40.0) * 60)
		}
	}

	originsStr := make([]string, n)
	for i, o := range req.Origins {
		originsStr[i] = fmt.Sprintf("%.4f,%.4f", o.Latitude, o.Longitude)
	}

	destinationsStr := make([]string, m)
	for i, d := range req.Destinations {
		destinationsStr[i] = fmt.Sprintf("%.4f,%.4f", d.Latitude, d.Longitude)
	}

	return &GetDistanceMatrixResponse{
		Matrix: &entity.DistanceMatrix{
			Origins:          originsStr,
			Destinations:     destinationsStr,
			DistancesKm:      distances,
			DurationsMinutes: durations,
		},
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

	return math.Round(earthRadiusKm*c*100) / 100
}

func generatePolyline(lat1, lng1, lat2, lng2 float64) string {
	return fmt.Sprintf("%.4f,%.4f;%.4f,%.4f", lat1, lng1, lat2, lng2)
}

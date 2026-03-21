package entity

type GeocodingResult struct {
	Address    string  `json:"address"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	Country    string  `json:"country"`
	PostalCode string  `json:"postal_code"`
}

type Route struct {
	DistanceKm      float64     `json:"distance_km"`
	DurationMinutes int         `json:"duration_minutes"`
	Polyline        string      `json:"polyline"`
	Steps           []RouteStep `json:"steps"`
}

type RouteStep struct {
	Instruction string  `json:"instruction"`
	DistanceKm  float64 `json:"distance_km"`
	DurationMin int     `json:"duration_minutes"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type DistanceMatrix struct {
	Origins          []string    `json:"origins"`
	Destinations     []string    `json:"destinations"`
	DistancesKm      [][]float64 `json:"distances_km"`
	DurationsMinutes [][]int     `json:"durations_minutes"`
}

package config

import "os"

type Config struct {
	Port                string
	UserService         string
	DriverService       string
	TripService         string
	PricingService      string
	PaymentService      string
	NotificationService string
	MapService          string
}

func Load() *Config {
	return &Config{
		Port:                getEnv("PORT", "8000"),
		UserService:         getEnv("USER_SERVICE_URL", "http://localhost:8001"),
		DriverService:       getEnv("DRIVER_SERVICE_URL", "http://localhost:8002"),
		TripService:         getEnv("TRIP_SERVICE_URL", "http://localhost:8003"),
		PricingService:      getEnv("PRICING_SERVICE_URL", "http://localhost:8004"),
		PaymentService:      getEnv("PAYMENT_SERVICE_URL", "http://localhost:8005"),
		NotificationService: getEnv("NOTIFICATION_SERVICE_URL", "http://localhost:8006"),
		MapService:          getEnv("MAP_SERVICE_URL", "http://localhost:8007"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

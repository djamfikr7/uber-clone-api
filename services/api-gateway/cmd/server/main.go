package main

import (
	"log"

	"github.com/fi/uber-clone/api-gateway/config"
	"github.com/fi/uber-clone/api-gateway/internal/proxy"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "api-gateway",
		})
	})

	serviceRouter := proxy.NewServiceRouter(
		cfg.UserService,
		cfg.DriverService,
		cfg.TripService,
		cfg.PricingService,
		cfg.PaymentService,
		cfg.NotificationService,
		cfg.MapService,
	)
	serviceRouter.SetupRoutes(router)

	port := cfg.Port
	log.Printf("API Gateway started on :%s\n", port)
	log.Printf("Routing to services:")
	log.Printf("  User Service: %s", cfg.UserService)
	log.Printf("  Driver Service: %s", cfg.DriverService)
	log.Printf("  Trip Service: %s", cfg.TripService)
	log.Printf("  Pricing Service: %s", cfg.PricingService)
	log.Printf("  Payment Service: %s", cfg.PaymentService)
	log.Printf("  Notification Service: %s", cfg.NotificationService)
	log.Printf("  Map Service: %s", cfg.MapService)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

package main

import (
	"log"
	"os"

	pricingHandler "github.com/fi/uber-clone/pricing-service/internal/handler/http"
	"github.com/fi/uber-clone/pricing-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	calculateFareUC := usecase.NewCalculateFareUseCase()
	getEstimateUC := usecase.NewGetEstimateUseCase()
	getSurgeUC := usecase.NewGetSurgeMultiplierUseCase()

	handler := pricingHandler.NewPricingHandler(calculateFareUC, getEstimateUC, getSurgeUC)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		pricing := api.Group("/pricing")
		{
			pricing.POST("/calculate", handler.CalculateFare)
			pricing.POST("/estimate", handler.GetEstimate)
			pricing.GET("/surge", handler.GetSurgeMultiplier)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8004"
	}

	log.Printf("Pricing Service started on :%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

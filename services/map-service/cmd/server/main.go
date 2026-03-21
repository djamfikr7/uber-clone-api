package main

import (
	"log"
	"os"

	mapHandler "github.com/fi/uber-clone/map-service/internal/handler/http"
	"github.com/fi/uber-clone/map-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	geocodeUC := usecase.NewGeocodeUseCase()
	reverseGeocodeUC := usecase.NewReverseGeocodeUseCase()
	calculateRouteUC := usecase.NewCalculateRouteUseCase()
	distanceMatrixUC := usecase.NewGetDistanceMatrixUseCase()

	handler := mapHandler.NewMapHandler(
		geocodeUC,
		reverseGeocodeUC,
		calculateRouteUC,
		distanceMatrixUC,
	)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		maps := api.Group("/maps")
		{
			maps.POST("/geocode", handler.Geocode)
			maps.POST("/reverse-geocode", handler.ReverseGeocode)
			maps.POST("/route", handler.CalculateRoute)
			maps.POST("/distance-matrix", handler.GetDistanceMatrix)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8007"
	}

	log.Printf("Map Service started on :%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

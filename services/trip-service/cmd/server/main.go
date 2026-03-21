package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	tripHttp "github.com/fi/uber-clone/trip-service/internal/handler/http"
	"github.com/fi/uber-clone/trip-service/internal/repository"
	"github.com/fi/uber-clone/trip-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://uber_user:uber_password@localhost:5432/uber_clone"
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	tripRepo := repository.NewPostgresTripRepository(pool)

	createTripUC := usecase.NewCreateTripUseCase(tripRepo)
	confirmTripUC := usecase.NewConfirmTripUseCase(tripRepo)
	arrivedTripUC := usecase.NewArrivedTripUseCase(tripRepo)
	startTripUC := usecase.NewStartTripUseCase(tripRepo)
	completeTripUC := usecase.NewCompleteTripUseCase(tripRepo)
	cancelTripUC := usecase.NewCancelTripUseCase(tripRepo)
	getTripUC := usecase.NewGetTripUseCase(tripRepo)
	getUserTripsUC := usecase.NewGetUserTripsUseCase(tripRepo)
	getDriverTripsUC := usecase.NewGetDriverTripsUseCase(tripRepo)
	rateTripUC := usecase.NewRateTripUseCase(nil, tripRepo)

	tripHandler := tripHttp.NewTripHandler(
		createTripUC, confirmTripUC, arrivedTripUC, startTripUC,
		completeTripUC, cancelTripUC, getTripUC, getUserTripsUC,
		getDriverTripsUC, rateTripUC,
	)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		trips := api.Group("/trips")
		{
			trips.POST("/", tripHandler.CreateTrip)
			trips.GET("/:tripId", tripHandler.GetTrip)
			trips.POST("/:tripId/confirm", tripHandler.ConfirmTrip)
			trips.POST("/:tripId/arrived", tripHandler.ArrivedTrip)
			trips.POST("/:tripId/start", tripHandler.StartTrip)
			trips.POST("/:tripId/complete", tripHandler.CompleteTrip)
			trips.POST("/:tripId/cancel", tripHandler.CancelTrip)
			trips.POST("/:tripId/rate", tripHandler.RateTrip)

			trips.GET("/user/:userId", tripHandler.GetUserTrips)
			trips.GET("/driver/:driverId", tripHandler.GetDriverTrips)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8003"
	}
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("Trip Service started on :%s\n", port)

	<-ctx.Done()
	stop()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	driverHttp "github.com/fi/uber-clone/driver-service/internal/handler/http"
	"github.com/fi/uber-clone/driver-service/internal/repository"
	"github.com/fi/uber-clone/driver-service/internal/usecase"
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

	driverRepo := repository.NewPostgresDriverRepository(pool)
	vehicleRepo := repository.NewPostgresVehicleRepository(pool)
	locationRepo := repository.NewPostgresLocationRepository(pool)

	registerDriverUC := usecase.NewRegisterDriverUseCase(driverRepo)
	approveDriverUC := usecase.NewApproveDriverUseCase(driverRepo)
	rejectDriverUC := usecase.NewRejectDriverUseCase(driverRepo)
	getVerificationUC := usecase.NewGetVerificationStatusUseCase(driverRepo)
	addVehicleUC := usecase.NewAddVehicleUseCase(vehicleRepo)
	updateVehicleUC := usecase.NewUpdateVehicleUseCase(vehicleRepo)
	setPrimaryVehicleUC := usecase.NewSetPrimaryVehicleUseCase(vehicleRepo)
	getDriverVehiclesUC := usecase.NewGetDriverVehiclesUseCase(vehicleRepo)
	goOnlineUC := usecase.NewGoOnlineUseCase(driverRepo, locationRepo)
	goOfflineUC := usecase.NewGoOfflineUseCase(driverRepo)
	updateLocationUC := usecase.NewUpdateLocationUseCase(locationRepo)
	getNearbyDriversUC := usecase.NewGetNearbyDriversUseCase(locationRepo)

	driverHandler := driverHttp.NewDriverHandler(
		registerDriverUC, approveDriverUC, rejectDriverUC, getVerificationUC,
		addVehicleUC, updateVehicleUC, setPrimaryVehicleUC, getDriverVehiclesUC,
		goOnlineUC, goOfflineUC, updateLocationUC, getNearbyDriversUC,
	)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		drivers := api.Group("/drivers")
		{
			drivers.POST("/", driverHandler.RegisterDriver)
			drivers.POST("/:driverId/approve", driverHandler.ApproveDriver)
			drivers.POST("/:driverId/reject", driverHandler.RejectDriver)
			drivers.GET("/:driverId/verification", driverHandler.GetVerificationStatus)
			drivers.GET("/:driverId/vehicles", driverHandler.GetDriverVehicles)
			drivers.POST("/:driverId/vehicles", driverHandler.AddVehicle)
			drivers.PUT("/:driverId/vehicles/:vehicleId", driverHandler.UpdateVehicle)
			drivers.PUT("/:driverId/vehicles/:vehicleId/primary", driverHandler.SetPrimaryVehicle)
			drivers.POST("/:driverId/online", driverHandler.GoOnline)
			drivers.POST("/:driverId/offline", driverHandler.GoOffline)
			drivers.PUT("/:driverId/location", driverHandler.UpdateLocation)
			drivers.GET("/nearby", driverHandler.GetNearbyDrivers)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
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

	log.Printf("Driver Service started on :%s\n", port)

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

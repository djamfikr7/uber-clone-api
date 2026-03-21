package usecase

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/fi/uber-clone/driver-service/internal/repository"
	"github.com/google/uuid"
)

type GoOnlineRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type GoOnlineUseCase struct {
	driverRepo  repository.DriverRepository
	locationRepo repository.LocationRepository
}

func NewGoOnlineUseCase(driverRepo repository.DriverRepository, locationRepo repository.LocationRepository) *GoOnlineUseCase {
	return &GoOnlineUseCase{driverRepo: driverRepo, locationRepo: locationRepo}
}

func (uc *GoOnlineUseCase) Execute(ctx context.Context, driverID string, req GoOnlineRequest) error {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}

	driver, err := uc.driverRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if driver == nil {
		return errors.New("driver not found")
	}

	if driver.Status != entity.DriverStatusApproved {
		return errors.New("driver not approved")
	}

	if err := uc.locationRepo.UpdateLocation(ctx, id, req.Latitude, req.Longitude); err != nil {
		return err
	}

	driver.Status = entity.DriverStatusOnline
	driver.UpdatedAt = time.Now()

	return uc.driverRepo.Update(ctx, driver)
}

type GoOfflineUseCase struct {
	driverRepo repository.DriverRepository
}

func NewGoOfflineUseCase(driverRepo repository.DriverRepository) *GoOfflineUseCase {
	return &GoOfflineUseCase{driverRepo: driverRepo}
}

func (uc *GoOfflineUseCase) Execute(ctx context.Context, driverID string) error {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}

	driver, err := uc.driverRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if driver == nil {
		return errors.New("driver not found")
	}

	driver.Status = entity.DriverStatusOffline
	driver.UpdatedAt = time.Now()

	return uc.driverRepo.Update(ctx, driver)
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Heading   float64 `json:"heading"`
	Speed     float64 `json:"speed"`
}

type UpdateLocationUseCase struct {
	locationRepo repository.LocationRepository
}

func NewUpdateLocationUseCase(locationRepo repository.LocationRepository) *UpdateLocationUseCase {
	return &UpdateLocationUseCase{locationRepo: locationRepo}
}

func (uc *UpdateLocationUseCase) Execute(ctx context.Context, driverID string, req UpdateLocationRequest) error {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}

	return uc.locationRepo.UpdateLocation(ctx, id, req.Latitude, req.Longitude)
}

type GetNearbyDriversUseCase struct {
	locationRepo repository.LocationRepository
}

func NewGetNearbyDriversUseCase(locationRepo repository.LocationRepository) *GetNearbyDriversUseCase {
	return &GetNearbyDriversUseCase{locationRepo: locationRepo}
}

func (uc *GetNearbyDriversUseCase) Execute(ctx context.Context, lat, lng, radiusKm float64, vehicleType string) ([]*entity.DriverLocation, error) {
	return uc.locationRepo.GetNearby(ctx, lat, lng, radiusKm, vehicleType)
}

func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}
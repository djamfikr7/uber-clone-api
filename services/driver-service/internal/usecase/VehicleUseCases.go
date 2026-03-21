package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/fi/uber-clone/driver-service/internal/repository"
	"github.com/google/uuid"
)

type AddVehicleRequest struct {
	Make         string `json:"make"`
	Model        string `json:"model"`
	Year         int    `json:"year"`
	LicensePlate string `json:"license_plate"`
	Color        string `json:"color"`
	Type         string `json:"type"`
	Capacity     int    `json:"capacity"`
	IsPrimary    bool   `json:"is_primary"`
}

type AddVehicleUseCase struct {
	vehicleRepo repository.VehicleRepository
}

func NewAddVehicleUseCase(vehicleRepo repository.VehicleRepository) *AddVehicleUseCase {
	return &AddVehicleUseCase{vehicleRepo: vehicleRepo}
}

func (uc *AddVehicleUseCase) Execute(ctx context.Context, driverID string, req AddVehicleRequest) (*entity.Vehicle, error) {
	did, err := uuid.Parse(driverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}

	if req.Make == "" || req.Model == "" || req.LicensePlate == "" {
		return nil, errors.New("make, model and license plate are required")
	}

	vehicleType := entity.VehicleType(req.Type)
	if vehicleType == "" {
		vehicleType = entity.VehicleTypeEconomy
	}

	vehicle := entity.NewVehicle(did, req.Make, req.Model, req.LicensePlate, req.Color, vehicleType, req.Year, req.Capacity)
	vehicle.IsPrimary = req.IsPrimary

	if req.IsPrimary {
		if err := uc.vehicleRepo.ClearPrimary(ctx, did); err != nil {
			return nil, err
		}
	}

	if err := uc.vehicleRepo.Create(ctx, vehicle); err != nil {
		return nil, err
	}

	return vehicle, nil
}

type UpdateVehicleRequest struct {
	Make         string `json:"make"`
	Model        string `json:"model"`
	Year         int    `json:"year"`
	LicensePlate string `json:"license_plate"`
	Color        string `json:"color"`
	Type         string `json:"type"`
	Capacity     int    `json:"capacity"`
}

type UpdateVehicleUseCase struct {
	vehicleRepo repository.VehicleRepository
}

func NewUpdateVehicleUseCase(vehicleRepo repository.VehicleRepository) *UpdateVehicleUseCase {
	return &UpdateVehicleUseCase{vehicleRepo: vehicleRepo}
}

func (uc *UpdateVehicleUseCase) Execute(ctx context.Context, driverID, vehicleID string, req UpdateVehicleRequest) (*entity.Vehicle, error) {
	did, err := uuid.Parse(driverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}
	vid, err := uuid.Parse(vehicleID)
	if err != nil {
		return nil, errors.New("invalid vehicle id format")
	}

	vehicle, err := uc.vehicleRepo.GetByID(ctx, vid)
	if err != nil {
		return nil, err
	}
	if vehicle == nil {
		return nil, errors.New("vehicle not found")
	}
	if vehicle.DriverID != did {
		return nil, errors.New("vehicle does not belong to driver")
	}

	if req.Make != "" {
		vehicle.Make = req.Make
	}
	if req.Model != "" {
		vehicle.Model = req.Model
	}
	if req.LicensePlate != "" {
		vehicle.LicensePlate = req.LicensePlate
	}
	if req.Color != "" {
		vehicle.Color = req.Color
	}
	if req.Type != "" {
		vehicle.Type = entity.VehicleType(req.Type)
	}
	vehicle.Year = req.Year
	vehicle.Capacity = req.Capacity
	vehicle.UpdatedAt = time.Now()

	if err := uc.vehicleRepo.Update(ctx, vehicle); err != nil {
		return nil, err
	}

	return vehicle, nil
}

type SetPrimaryVehicleUseCase struct {
	vehicleRepo repository.VehicleRepository
}

func NewSetPrimaryVehicleUseCase(vehicleRepo repository.VehicleRepository) *SetPrimaryVehicleUseCase {
	return &SetPrimaryVehicleUseCase{vehicleRepo: vehicleRepo}
}

func (uc *SetPrimaryVehicleUseCase) Execute(ctx context.Context, driverID, vehicleID string) error {
	did, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}
	vid, err := uuid.Parse(vehicleID)
	if err != nil {
		return errors.New("invalid vehicle id format")
	}

	vehicle, err := uc.vehicleRepo.GetByID(ctx, vid)
	if err != nil {
		return err
	}
	if vehicle == nil {
		return errors.New("vehicle not found")
	}
	if vehicle.DriverID != did {
		return errors.New("vehicle does not belong to driver")
	}

	return uc.vehicleRepo.SetPrimary(ctx, did, vid)
}

type GetDriverVehiclesUseCase struct {
	vehicleRepo repository.VehicleRepository
}

func NewGetDriverVehiclesUseCase(vehicleRepo repository.VehicleRepository) *GetDriverVehiclesUseCase {
	return &GetDriverVehiclesUseCase{vehicleRepo: vehicleRepo}
}

func (uc *GetDriverVehiclesUseCase) Execute(ctx context.Context, driverID string) ([]*entity.Vehicle, error) {
	did, err := uuid.Parse(driverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}

	return uc.vehicleRepo.GetByDriverID(ctx, did)
}
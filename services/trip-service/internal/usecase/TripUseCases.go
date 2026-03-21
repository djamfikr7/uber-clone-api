package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/fi/uber-clone/trip-service/internal/domain/entity"
	"github.com/fi/uber-clone/trip-service/internal/repository"
	"github.com/google/uuid"
)

type CreateTripRequest struct {
	UserID         string  `json:"user_id"`
	PickupAddress  string  `json:"pickup_address"`
	PickupLat      float64 `json:"pickup_lat"`
	PickupLng      float64 `json:"pickup_lng"`
	DropoffAddress string  `json:"dropoff_address"`
	DropoffLat     float64 `json:"dropoff_lat"`
	DropoffLng     float64 `json:"dropoff_lng"`
	VehicleType    string  `json:"vehicle_type"`
	EstimatedFare  float64 `json:"estimated_fare"`
}

type CreateTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewCreateTripUseCase(tripRepo repository.TripRepository) *CreateTripUseCase {
	return &CreateTripUseCase{tripRepo: tripRepo}
}

func (uc *CreateTripUseCase) Execute(ctx context.Context, req CreateTripRequest) (*entity.Trip, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	activeTrip, _ := uc.tripRepo.GetActiveByUserID(ctx, userID)
	if activeTrip != nil {
		return nil, errors.New("user already has an active trip")
	}

	trip := entity.NewTrip(
		userID,
		req.PickupAddress, req.PickupLat, req.PickupLng,
		req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		req.VehicleType, req.EstimatedFare,
	)

	if err := uc.tripRepo.Create(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type ConfirmTripRequest struct {
	DriverID  string `json:"driver_id"`
	VehicleID string `json:"vehicle_id"`
}

type ConfirmTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewConfirmTripUseCase(tripRepo repository.TripRepository) *ConfirmTripUseCase {
	return &ConfirmTripUseCase{tripRepo: tripRepo}
}

func (uc *ConfirmTripUseCase) Execute(ctx context.Context, tripID string, req ConfirmTripRequest) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	driverID, err := uuid.Parse(req.DriverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}

	vehicleID, err := uuid.Parse(req.VehicleID)
	if err != nil {
		return nil, errors.New("invalid vehicle id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if !trip.CanTransitionTo(entity.TripStatusConfirmed) {
		return nil, errors.New("invalid state transition")
	}

	trip.DriverID = driverID
	trip.VehicleID = vehicleID
	now := time.Now()
	trip.Status = entity.TripStatusConfirmed
	trip.ConfirmedAt = &now
	trip.UpdatedAt = now

	if err := uc.tripRepo.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type ArrivedTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewArrivedTripUseCase(tripRepo repository.TripRepository) *ArrivedTripUseCase {
	return &ArrivedTripUseCase{tripRepo: tripRepo}
}

func (uc *ArrivedTripUseCase) Execute(ctx context.Context, tripID string) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if !trip.CanTransitionTo(entity.TripStatusArrived) {
		return nil, errors.New("invalid state transition")
	}

	now := time.Now()
	trip.Status = entity.TripStatusArrived
	trip.ArrivedAt = &now
	trip.UpdatedAt = now

	if err := uc.tripRepo.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type StartTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewStartTripUseCase(tripRepo repository.TripRepository) *StartTripUseCase {
	return &StartTripUseCase{tripRepo: tripRepo}
}

func (uc *StartTripUseCase) Execute(ctx context.Context, tripID string, otp string) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if trip.OTP != otp {
		return nil, errors.New("invalid otp")
	}

	if !trip.CanTransitionTo(entity.TripStatusStarted) {
		return nil, errors.New("invalid state transition")
	}

	now := time.Now()
	trip.Status = entity.TripStatusStarted
	trip.StartedAt = &now
	trip.UpdatedAt = now

	if err := uc.tripRepo.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type CompleteTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewCompleteTripUseCase(tripRepo repository.TripRepository) *CompleteTripUseCase {
	return &CompleteTripUseCase{tripRepo: tripRepo}
}

func (uc *CompleteTripUseCase) Execute(ctx context.Context, tripID string, finalFare float64, distanceKm float64, durationMinutes int) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if !trip.CanTransitionTo(entity.TripStatusCompleted) {
		return nil, errors.New("invalid state transition")
	}

	now := time.Now()
	trip.Status = entity.TripStatusCompleted
	trip.CompletedAt = &now
	trip.FinalFare = finalFare
	trip.DistanceKm = distanceKm
	trip.DurationMinutes = durationMinutes
	trip.UpdatedAt = now

	if err := uc.tripRepo.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type CancelTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewCancelTripUseCase(tripRepo repository.TripRepository) *CancelTripUseCase {
	return &CancelTripUseCase{tripRepo: tripRepo}
}

func (uc *CancelTripUseCase) Execute(ctx context.Context, tripID string, reason string) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if !trip.CanTransitionTo(entity.TripStatusCancelled) {
		return nil, errors.New("invalid state transition")
	}

	now := time.Now()
	trip.Status = entity.TripStatusCancelled
	trip.CancelledAt = &now
	trip.CancelReason = reason
	trip.UpdatedAt = now

	if err := uc.tripRepo.Update(ctx, trip); err != nil {
		return nil, err
	}

	return trip, nil
}

type GetTripUseCase struct {
	tripRepo repository.TripRepository
}

func NewGetTripUseCase(tripRepo repository.TripRepository) *GetTripUseCase {
	return &GetTripUseCase{tripRepo: tripRepo}
}

func (uc *GetTripUseCase) Execute(ctx context.Context, tripID string) (*entity.Trip, error) {
	id, err := uuid.Parse(tripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	trip, err := uc.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	return trip, nil
}

type GetUserTripsUseCase struct {
	tripRepo repository.TripRepository
}

func NewGetUserTripsUseCase(tripRepo repository.TripRepository) *GetUserTripsUseCase {
	return &GetUserTripsUseCase{tripRepo: tripRepo}
}

func (uc *GetUserTripsUseCase) Execute(ctx context.Context, userID string) ([]*entity.Trip, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	return uc.tripRepo.GetByUserID(ctx, uid)
}

type GetDriverTripsUseCase struct {
	tripRepo repository.TripRepository
}

func NewGetDriverTripsUseCase(tripRepo repository.TripRepository) *GetDriverTripsUseCase {
	return &GetDriverTripsUseCase{tripRepo: tripRepo}
}

func (uc *GetDriverTripsUseCase) Execute(ctx context.Context, driverID string) ([]*entity.Trip, error) {
	did, err := uuid.Parse(driverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}

	return uc.tripRepo.GetByDriverID(ctx, did)
}
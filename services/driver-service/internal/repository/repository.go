package repository

import (
	"context"
	"time"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/google/uuid"
)

type DriverRepository interface {
	Create(ctx context.Context, driver *entity.Driver) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Driver, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) (*entity.Driver, error)
	Update(ctx context.Context, driver *entity.Driver) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *entity.Vehicle) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Vehicle, error)
	GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*entity.Vehicle, error)
	GetPrimaryByDriverID(ctx context.Context, driverID uuid.UUID) (*entity.Vehicle, error)
	Update(ctx context.Context, vehicle *entity.Vehicle) error
	Delete(ctx context.Context, id uuid.UUID) error
	SetPrimary(ctx context.Context, driverID, vehicleID uuid.UUID) error
	ClearPrimary(ctx context.Context, driverID uuid.UUID) error
}

type LocationRepository interface {
	UpdateLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error
	GetLocation(ctx context.Context, driverID uuid.UUID) (*entity.Location, error)
	GetNearby(ctx context.Context, lat, lng, radiusKm float64, vehicleType string) ([]*entity.DriverLocation, error)
}

type DriverSessionRepository interface {
	Create(ctx context.Context, session *entity.DriverSession) error
	GetActiveByRefreshTokenHash(ctx context.Context, refreshTokenHash string, now time.Time) (*entity.DriverSession, error)
	Revoke(ctx context.Context, id uuid.UUID, at time.Time) error
}
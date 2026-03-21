package repository

import (
	"context"

	"github.com/fi/uber-clone/trip-service/internal/domain/entity"
	"github.com/google/uuid"
)

type TripRepository interface {
	Create(ctx context.Context, trip *entity.Trip) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Trip, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Trip, error)
	GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*entity.Trip, error)
	GetActiveByUserID(ctx context.Context, userID uuid.UUID) (*entity.Trip, error)
	GetActiveByDriverID(ctx context.Context, driverID uuid.UUID) (*entity.Trip, error)
	Update(ctx context.Context, trip *entity.Trip) error
}

type RatingRepository interface {
	Create(ctx context.Context, rating *entity.Rating) error
	GetByTripID(ctx context.Context, tripID uuid.UUID) (*entity.Rating, error)
	GetByRateeID(ctx context.Context, rateeID uuid.UUID) ([]*entity.Rating, error)
}
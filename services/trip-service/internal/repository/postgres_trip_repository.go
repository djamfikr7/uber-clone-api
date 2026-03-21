package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fi/uber-clone/trip-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTripRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTripRepository(pool *pgxpool.Pool) *PostgresTripRepository {
	return &PostgresTripRepository{pool: pool}
}

func (r *PostgresTripRepository) Create(ctx context.Context, trip *entity.Trip) error {
	query := `
		INSERT INTO trips (id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)
	`
	_, err := r.pool.Exec(ctx, query,
		trip.ID, trip.UserID, trip.DriverID, trip.VehicleID, trip.PickupAddress, trip.PickupLat, trip.PickupLng,
		trip.DropoffAddress, trip.DropoffLat, trip.DropoffLng, trip.VehicleType, trip.Status, trip.EstimatedFare, trip.FinalFare,
		trip.DistanceKm, trip.DurationMinutes, trip.OTP, trip.RequestedAt, trip.ConfirmedAt, trip.ArrivedAt, trip.StartedAt,
		trip.CompletedAt, trip.CancelledAt, trip.CancelReason, trip.CreatedAt, trip.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create trip: %w", err)
	}
	return nil
}

func (r *PostgresTripRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Trip, error) {
	query := `
		SELECT id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at
		FROM trips WHERE id = $1
	`
	var t entity.Trip
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.UserID, &t.DriverID, &t.VehicleID, &t.PickupAddress, &t.PickupLat, &t.PickupLng,
		&t.DropoffAddress, &t.DropoffLat, &t.DropoffLng, &t.VehicleType, &t.Status, &t.EstimatedFare, &t.FinalFare,
		&t.DistanceKm, &t.DurationMinutes, &t.OTP, &t.RequestedAt, &t.ConfirmedAt, &t.ArrivedAt, &t.StartedAt,
		&t.CompletedAt, &t.CancelledAt, &t.CancelReason, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get trip: %w", err)
	}
	return &t, nil
}

func (r *PostgresTripRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Trip, error) {
	query := `
		SELECT id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at
		FROM trips WHERE user_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTrips(rows)
}

func (r *PostgresTripRepository) GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*entity.Trip, error) {
	query := `
		SELECT id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at
		FROM trips WHERE driver_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, driverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTrips(rows)
}

func (r *PostgresTripRepository) GetActiveByUserID(ctx context.Context, userID uuid.UUID) (*entity.Trip, error) {
	query := `
		SELECT id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at
		FROM trips WHERE user_id = $1 AND status IN ('requested', 'confirmed', 'arrived', 'started')
		ORDER BY created_at DESC LIMIT 1
	`
	var t entity.Trip
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&t.ID, &t.UserID, &t.DriverID, &t.VehicleID, &t.PickupAddress, &t.PickupLat, &t.PickupLng,
		&t.DropoffAddress, &t.DropoffLat, &t.DropoffLng, &t.VehicleType, &t.Status, &t.EstimatedFare, &t.FinalFare,
		&t.DistanceKm, &t.DurationMinutes, &t.OTP, &t.RequestedAt, &t.ConfirmedAt, &t.ArrivedAt, &t.StartedAt,
		&t.CompletedAt, &t.CancelledAt, &t.CancelReason, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active trip: %w", err)
	}
	return &t, nil
}

func (r *PostgresTripRepository) GetActiveByDriverID(ctx context.Context, driverID uuid.UUID) (*entity.Trip, error) {
	query := `
		SELECT id, user_id, driver_id, vehicle_id, pickup_address, pickup_lat, pickup_lng,
			dropoff_address, dropoff_lat, dropoff_lng, vehicle_type, status, estimated_fare, final_fare,
			distance_km, duration_minutes, otp, requested_at, confirmed_at, arrived_at, started_at,
			completed_at, cancelled_at, cancel_reason, created_at, updated_at
		FROM trips WHERE driver_id = $1 AND status IN ('requested', 'confirmed', 'arrived', 'started')
		ORDER BY created_at DESC LIMIT 1
	`
	var t entity.Trip
	err := r.pool.QueryRow(ctx, query, driverID).Scan(
		&t.ID, &t.UserID, &t.DriverID, &t.VehicleID, &t.PickupAddress, &t.PickupLat, &t.PickupLng,
		&t.DropoffAddress, &t.DropoffLat, &t.DropoffLng, &t.VehicleType, &t.Status, &t.EstimatedFare, &t.FinalFare,
		&t.DistanceKm, &t.DurationMinutes, &t.OTP, &t.RequestedAt, &t.ConfirmedAt, &t.ArrivedAt, &t.StartedAt,
		&t.CompletedAt, &t.CancelledAt, &t.CancelReason, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active trip: %w", err)
	}
	return &t, nil
}

func (r *PostgresTripRepository) Update(ctx context.Context, trip *entity.Trip) error {
	query := `
		UPDATE trips SET
			driver_id = $2, vehicle_id = $3, status = $4, estimated_fare = $5, final_fare = $6,
			distance_km = $7, duration_minutes = $8, otp = $9, confirmed_at = $10, arrived_at = $11,
			started_at = $12, completed_at = $13, cancelled_at = $14, cancel_reason = $15, updated_at = $16
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		trip.ID, trip.DriverID, trip.VehicleID, trip.Status, trip.EstimatedFare, trip.FinalFare,
		trip.DistanceKm, trip.DurationMinutes, trip.OTP, trip.ConfirmedAt, trip.ArrivedAt,
		trip.StartedAt, trip.CompletedAt, trip.CancelledAt, trip.CancelReason, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("failed to update trip: %w", err)
	}
	return nil
}

func scanTrips(rows pgx.Rows) ([]*entity.Trip, error) {
	var trips []*entity.Trip
	for rows.Next() {
		var t entity.Trip
		err := rows.Scan(
			&t.ID, &t.UserID, &t.DriverID, &t.VehicleID, &t.PickupAddress, &t.PickupLat, &t.PickupLng,
			&t.DropoffAddress, &t.DropoffLat, &t.DropoffLng, &t.VehicleType, &t.Status, &t.EstimatedFare, &t.FinalFare,
			&t.DistanceKm, &t.DurationMinutes, &t.OTP, &t.RequestedAt, &t.ConfirmedAt, &t.ArrivedAt, &t.StartedAt,
			&t.CompletedAt, &t.CancelledAt, &t.CancelReason, &t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		trips = append(trips, &t)
	}
	return trips, rows.Err()
}
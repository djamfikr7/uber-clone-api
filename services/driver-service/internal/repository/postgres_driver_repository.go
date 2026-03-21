package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresDriverRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresDriverRepository(pool *pgxpool.Pool) *PostgresDriverRepository {
	return &PostgresDriverRepository{pool: pool}
}

func (r *PostgresDriverRepository) Create(ctx context.Context, driver *entity.Driver) error {
	query := `
		INSERT INTO drivers (id, user_id, email, full_name, phone_number, license_number, rating, total_rides, acceptance_rate, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.pool.Exec(ctx, query,
		driver.ID, driver.UserID, driver.Email, driver.FullName, driver.PhoneNumber,
		driver.LicenseNumber, driver.Rating, driver.TotalRides, driver.AcceptanceRate,
		driver.Status, driver.CreatedAt, driver.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}
	return nil
}

func (r *PostgresDriverRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Driver, error) {
	query := `
		SELECT id, user_id, email, full_name, phone_number, license_number, rating, total_rides, acceptance_rate, status, created_at, updated_at
		FROM drivers WHERE id = $1
	`
	var d entity.Driver
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.UserID, &d.Email, &d.FullName, &d.PhoneNumber,
		&d.LicenseNumber, &d.Rating, &d.TotalRides, &d.AcceptanceRate,
		&d.Status, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get driver by id: %w", err)
	}
	return &d, nil
}

func (r *PostgresDriverRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*entity.Driver, error) {
	query := `
		SELECT id, user_id, email, full_name, phone_number, license_number, rating, total_rides, acceptance_rate, status, created_at, updated_at
		FROM drivers WHERE user_id = $1
	`
	var d entity.Driver
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&d.ID, &d.UserID, &d.Email, &d.FullName, &d.PhoneNumber,
		&d.LicenseNumber, &d.Rating, &d.TotalRides, &d.AcceptanceRate,
		&d.Status, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get driver by user id: %w", err)
	}
	return &d, nil
}

func (r *PostgresDriverRepository) Update(ctx context.Context, driver *entity.Driver) error {
	query := `
		UPDATE drivers SET
			email = $2, full_name = $3, phone_number = $4, license_number = $5,
			rating = $6, total_rides = $7, acceptance_rate = $8, status = $9, updated_at = $10
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		driver.ID, driver.Email, driver.FullName, driver.PhoneNumber, driver.LicenseNumber,
		driver.Rating, driver.TotalRides, driver.AcceptanceRate, driver.Status, driver.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update driver: %w", err)
	}
	return nil
}

func (r *PostgresDriverRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM drivers WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete driver: %w", err)
	}
	return nil
}
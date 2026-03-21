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

type PostgresVehicleRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresVehicleRepository(pool *pgxpool.Pool) *PostgresVehicleRepository {
	return &PostgresVehicleRepository{pool: pool}
}

func (r *PostgresVehicleRepository) Create(ctx context.Context, vehicle *entity.Vehicle) error {
	query := `
		INSERT INTO vehicles (id, driver_id, make, model, year, license_plate, color, type, is_primary, capacity, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.pool.Exec(ctx, query,
		vehicle.ID, vehicle.DriverID, vehicle.Make, vehicle.Model, vehicle.Year,
		vehicle.LicensePlate, vehicle.Color, vehicle.Type, vehicle.IsPrimary,
		vehicle.Capacity, vehicle.CreatedAt, vehicle.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create vehicle: %w", err)
	}
	return nil
}

func (r *PostgresVehicleRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Vehicle, error) {
	query := `
		SELECT id, driver_id, make, model, year, license_plate, color, type, is_primary, capacity, created_at, updated_at
		FROM vehicles WHERE id = $1
	`
	var v entity.Vehicle
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&v.ID, &v.DriverID, &v.Make, &v.Model, &v.Year,
		&v.LicensePlate, &v.Color, &v.Type, &v.IsPrimary,
		&v.Capacity, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vehicle by id: %w", err)
	}
	return &v, nil
}

func (r *PostgresVehicleRepository) GetByDriverID(ctx context.Context, driverID uuid.UUID) ([]*entity.Vehicle, error) {
	query := `
		SELECT id, driver_id, make, model, year, license_plate, color, type, is_primary, capacity, created_at, updated_at
		FROM vehicles WHERE driver_id = $1 ORDER BY is_primary DESC, created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, driverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []*entity.Vehicle
	for rows.Next() {
		var v entity.Vehicle
		err := rows.Scan(
			&v.ID, &v.DriverID, &v.Make, &v.Model, &v.Year,
			&v.LicensePlate, &v.Color, &v.Type, &v.IsPrimary,
			&v.Capacity, &v.CreatedAt, &v.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, &v)
	}
	return vehicles, rows.Err()
}

func (r *PostgresVehicleRepository) GetPrimaryByDriverID(ctx context.Context, driverID uuid.UUID) (*entity.Vehicle, error) {
	query := `
		SELECT id, driver_id, make, model, year, license_plate, color, type, is_primary, capacity, created_at, updated_at
		FROM vehicles WHERE driver_id = $1 AND is_primary = true
	`
	var v entity.Vehicle
	err := r.pool.QueryRow(ctx, query, driverID).Scan(
		&v.ID, &v.DriverID, &v.Make, &v.Model, &v.Year,
		&v.LicensePlate, &v.Color, &v.Type, &v.IsPrimary,
		&v.Capacity, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get primary vehicle: %w", err)
	}
	return &v, nil
}

func (r *PostgresVehicleRepository) Update(ctx context.Context, vehicle *entity.Vehicle) error {
	query := `
		UPDATE vehicles SET
			make = $2, model = $3, year = $4, license_plate = $5,
			color = $6, type = $7, is_primary = $8, capacity = $9, updated_at = $10
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		vehicle.ID, vehicle.Make, vehicle.Model, vehicle.Year, vehicle.LicensePlate,
		vehicle.Color, vehicle.Type, vehicle.IsPrimary, vehicle.Capacity, vehicle.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update vehicle: %w", err)
	}
	return nil
}

func (r *PostgresVehicleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM vehicles WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete vehicle: %w", err)
	}
	return nil
}

func (r *PostgresVehicleRepository) SetPrimary(ctx context.Context, driverID, vehicleID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `UPDATE vehicles SET is_primary = false WHERE driver_id = $1`, driverID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `UPDATE vehicles SET is_primary = true WHERE id = $1 AND driver_id = $2`, vehicleID, driverID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresVehicleRepository) ClearPrimary(ctx context.Context, driverID uuid.UUID) error {
	query := `UPDATE vehicles SET is_primary = false WHERE driver_id = $1`
	_, err := r.pool.Exec(ctx, query, driverID)
	return err
}
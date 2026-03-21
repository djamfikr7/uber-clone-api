package repository

import (
	"context"
	"fmt"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresLocationRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresLocationRepository(pool *pgxpool.Pool) *PostgresLocationRepository {
	return &PostgresLocationRepository{pool: pool}
}

func (r *PostgresLocationRepository) UpdateLocation(ctx context.Context, driverID uuid.UUID, lat, lng float64) error {
	query := `
		INSERT INTO driver_locations (driver_id, latitude, longitude, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (driver_id) DO UPDATE SET latitude = $2, longitude = $3, updated_at = NOW()
	`
	_, err := r.pool.Exec(ctx, query, driverID, lat, lng)
	if err != nil {
		return fmt.Errorf("failed to update location: %w", err)
	}
	return nil
}

func (r *PostgresLocationRepository) GetLocation(ctx context.Context, driverID uuid.UUID) (*entity.Location, error) {
	query := `
		SELECT driver_id, latitude, longitude, heading, speed, updated_at
		FROM driver_locations WHERE driver_id = $1
	`
	var loc entity.Location
	err := r.pool.QueryRow(ctx, query, driverID).Scan(
		&loc.DriverID, &loc.Latitude, &loc.Longitude, &loc.Heading, &loc.Speed, &loc.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get location: %w", err)
	}
	return &loc, nil
}

func (r *PostgresLocationRepository) GetNearby(ctx context.Context, lat, lng, radiusKm float64, vehicleType string) ([]*entity.DriverLocation, error) {
	query := `
		SELECT dl.driver_id, dl.latitude, dl.longitude,
			(6371 * acos(cos(radians($1)) * cos(radians(dl.latitude)) * cos(radians(dl.longitude) - radians($2)) + sin(radians($1)) * sin(radians(dl.latitude)))) AS distance,
			v.type, d.rating
		FROM driver_locations dl
		JOIN drivers d ON dl.driver_id = d.id
		JOIN vehicles v ON v.driver_id = d.id AND v.is_primary = true
		WHERE d.status = 'online'
			AND (6371 * acos(cos(radians($1)) * cos(radians(dl.latitude)) * cos(radians(dl.longitude) - radians($2)) + sin(radians($1)) * sin(radians(dl.latitude)))) <= $4
			AND ($5 = '' OR v.type = $5)
		ORDER BY distance ASC
		LIMIT 20
	`
	rows, err := r.pool.Query(ctx, query, lat, lng, lng, radiusKm, vehicleType)
	if err != nil {
		return nil, fmt.Errorf("failed to get nearby drivers: %w", err)
	}
	defer rows.Close()

	var drivers []*entity.DriverLocation
	for rows.Next() {
		var d entity.DriverLocation
		err := rows.Scan(&d.DriverID, &d.Latitude, &d.Longitude, &d.Distance, &d.VehicleType, &d.Rating)
		if err != nil {
			return nil, err
		}
		drivers = append(drivers, &d)
	}
	return drivers, rows.Err()
}
package repository

import (
	"context"
	"errors"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAddressRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresAddressRepository(pool *pgxpool.Pool) *PostgresAddressRepository {
	return &PostgresAddressRepository{pool: pool}
}

func (r *PostgresAddressRepository) Create(ctx context.Context, address *entity.Address) error {
	query := `
		INSERT INTO addresses (id, user_id, label, street, city, state, postal_code, country, latitude, longitude, is_default, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.pool.Exec(ctx, query,
		address.ID, address.UserID, address.Label, address.Street, address.City,
		address.State, address.PostalCode, address.Country, address.Latitude,
		address.Longitude, address.IsDefault, address.CreatedAt, address.UpdatedAt,
	)
	return err
}

func (r *PostgresAddressRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Address, error) {
	query := `
		SELECT id, user_id, label, street, city, state, postal_code, country, latitude, longitude, is_default, created_at, updated_at
		FROM addresses WHERE id = $1
	`
	var a entity.Address
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&a.ID, &a.UserID, &a.Label, &a.Street, &a.City, &a.State,
		&a.PostalCode, &a.Country, &a.Latitude, &a.Longitude, &a.IsDefault,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *PostgresAddressRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Address, error) {
	query := `
		SELECT id, user_id, label, street, city, state, postal_code, country, latitude, longitude, is_default, created_at, updated_at
		FROM addresses WHERE user_id = $1 ORDER BY is_default DESC, created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*entity.Address
	for rows.Next() {
		var a entity.Address
		err := rows.Scan(
			&a.ID, &a.UserID, &a.Label, &a.Street, &a.City, &a.State,
			&a.PostalCode, &a.Country, &a.Latitude, &a.Longitude, &a.IsDefault,
			&a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, &a)
	}
	return addresses, rows.Err()
}

func (r *PostgresAddressRepository) Update(ctx context.Context, address *entity.Address) error {
	query := `
		UPDATE addresses SET label = $1, street = $2, city = $3, state = $4, postal_code = $5,
		country = $6, latitude = $7, longitude = $8, is_default = $9, updated_at = $10
		WHERE id = $11
	`
	address.UpdatedAt = address.CreatedAt
	_, err := r.pool.Exec(ctx, query,
		address.Label, address.Street, address.City, address.State,
		address.PostalCode, address.Country, address.Latitude, address.Longitude,
		address.IsDefault, address.UpdatedAt, address.ID,
	)
	return err
}

func (r *PostgresAddressRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM addresses WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *PostgresAddressRepository) SetDefault(ctx context.Context, userID, addressID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `UPDATE addresses SET is_default = false WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `UPDATE addresses SET is_default = true WHERE id = $1 AND user_id = $2`, addressID, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresAddressRepository) ClearDefault(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE addresses SET is_default = false WHERE user_id = $1`
	_, err := r.pool.Exec(ctx, query, userID)
	return err
}

func (r *PostgresAddressRepository) GetDefault(ctx context.Context, userID uuid.UUID) (*entity.Address, error) {
	query := `
		SELECT id, user_id, label, street, city, state, postal_code, country, latitude, longitude, is_default, created_at, updated_at
		FROM addresses WHERE user_id = $1 AND is_default = true
	`
	var a entity.Address
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&a.ID, &a.UserID, &a.Label, &a.Street, &a.City, &a.State,
		&a.PostalCode, &a.Country, &a.Latitude, &a.Longitude, &a.IsDefault,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
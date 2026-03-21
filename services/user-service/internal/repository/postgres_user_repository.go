package repository

import (
	"context"
	"fmt"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		pool: pool,
	}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (
			id, phone_number, email, password_hash, full_name, 
			profile_picture_url, preferred_language, preferred_currency, 
			notification_enabled, marketing_consent, status, 
			email_verified, phone_verified, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
	`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.PhoneNumber, user.Email, user.PasswordHash, user.FullName,
		user.ProfilePictureURL, user.PreferredLanguage, user.PreferredCurrency,
		user.NotificationEnabled, user.MarketingConsent, user.Status,
		user.EmailVerified, user.PhoneVerified, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	query := `
		SELECT
			id, phone_number, email, password_hash, full_name,
			profile_picture_url, preferred_language, preferred_currency,
			notification_enabled, marketing_consent, status,
			email_verified, phone_verified, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.PhoneNumber, &user.Email, &user.PasswordHash, &user.FullName,
		&user.ProfilePictureURL, &user.PreferredLanguage, &user.PreferredCurrency,
		&user.NotificationEnabled, &user.MarketingConsent, &user.Status,
		&user.EmailVerified, &user.PhoneVerified, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error) {
	query := `
		SELECT
			id, phone_number, email, password_hash, full_name,
			profile_picture_url, preferred_language, preferred_currency,
			notification_enabled, marketing_consent, status,
			email_verified, phone_verified, created_at, updated_at, deleted_at
		FROM users
		WHERE phone_number = $1 AND deleted_at IS NULL
	`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, phoneNumber).Scan(
		&user.ID, &user.PhoneNumber, &user.Email, &user.PasswordHash, &user.FullName,
		&user.ProfilePictureURL, &user.PreferredLanguage, &user.PreferredCurrency,
		&user.NotificationEnabled, &user.MarketingConsent, &user.Status,
		&user.EmailVerified, &user.PhoneVerified, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by phone number: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `
		SELECT
			id, phone_number, email, password_hash, full_name,
			profile_picture_url, preferred_language, preferred_currency,
			notification_enabled, marketing_consent, status,
			email_verified, phone_verified, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.PhoneNumber, &user.Email, &user.PasswordHash, &user.FullName,
		&user.ProfilePictureURL, &user.PreferredLanguage, &user.PreferredCurrency,
		&user.NotificationEnabled, &user.MarketingConsent, &user.Status,
		&user.EmailVerified, &user.PhoneVerified, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users SET
			phone_number = $2, email = $3, full_name = $4, 
			profile_picture_url = $5, preferred_language = $6, preferred_currency = $7, 
			notification_enabled = $8, marketing_consent = $9, status = $10, 
			email_verified = $11, phone_verified = $12, updated_at = $13
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query,
		user.ID, user.PhoneNumber, user.Email, user.FullName,
		user.ProfilePictureURL, user.PreferredLanguage, user.PreferredCurrency,
		user.NotificationEnabled, user.MarketingConsent, user.Status,
		user.EmailVerified, user.PhoneVerified, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE users SET deleted_at = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

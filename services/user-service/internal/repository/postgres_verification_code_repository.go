package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresVerificationCodeRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresVerificationCodeRepository(pool *pgxpool.Pool) *PostgresVerificationCodeRepository {
	return &PostgresVerificationCodeRepository{pool: pool}
}

func (r *PostgresVerificationCodeRepository) Create(ctx context.Context, code *entity.VerificationCode) error {
	query := `
		INSERT INTO verification_codes (
			id, user_id, phone_number, email, code, type, attempts, expires_at, verified_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`
	_, err := r.pool.Exec(ctx, query,
		code.ID, code.UserID, code.PhoneNumber, nullIfEmpty(code.Email), code.Code, code.Type, code.Attempts, code.ExpiresAt, code.VerifiedAt, code.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create verification code: %w", err)
	}
	return nil
}

func (r *PostgresVerificationCodeRepository) GetLatestUnverified(ctx context.Context, phoneNumber, codeType string) (*entity.VerificationCode, error) {
	query := `
		SELECT
			id, user_id, phone_number, COALESCE(email,''), code, type, attempts, expires_at, verified_at, created_at
		FROM verification_codes
		WHERE phone_number = $1 AND type = $2 AND verified_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`
	var rec entity.VerificationCode
	var userID *uuid.UUID
	var verifiedAt *time.Time
	err := r.pool.QueryRow(ctx, query, phoneNumber, codeType).Scan(
		&rec.ID, &userID, &rec.PhoneNumber, &rec.Email, &rec.Code, &rec.Type, &rec.Attempts, &rec.ExpiresAt, &verifiedAt, &rec.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get latest verification code: %w", err)
	}
	rec.UserID = userID
	rec.VerifiedAt = verifiedAt
	return &rec, nil
}

func (r *PostgresVerificationCodeRepository) IncrementAttempts(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE verification_codes SET attempts = attempts + 1 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to increment attempts: %w", err)
	}
	return nil
}

func (r *PostgresVerificationCodeRepository) MarkVerified(ctx context.Context, id uuid.UUID, at time.Time) error {
	query := `UPDATE verification_codes SET verified_at = $2 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id, at)
	if err != nil {
		return fmt.Errorf("failed to mark verified: %w", err)
	}
	return nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}


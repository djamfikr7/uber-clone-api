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

type PostgresUserSessionRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserSessionRepository(pool *pgxpool.Pool) *PostgresUserSessionRepository {
	return &PostgresUserSessionRepository{pool: pool}
}

func (r *PostgresUserSessionRepository) Create(ctx context.Context, session *entity.UserSession) error {
	query := `
		INSERT INTO user_sessions (
			id, user_id, refresh_token_hash, expires_at, created_at, revoked_at
		) VALUES ($1,$2,$3,$4,$5,$6)
	`
	_, err := r.pool.Exec(ctx, query,
		session.ID, session.UserID, session.RefreshTokenHash, session.ExpiresAt, session.CreatedAt, session.RevokedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user session: %w", err)
	}
	return nil
}

func (r *PostgresUserSessionRepository) GetActiveByRefreshTokenHash(ctx context.Context, refreshTokenHash string, now time.Time) (*entity.UserSession, error) {
	query := `
		SELECT
			id, user_id, refresh_token_hash, expires_at, created_at, revoked_at
		FROM user_sessions
		WHERE refresh_token_hash = $1 AND revoked_at IS NULL AND expires_at > $2
		ORDER BY created_at DESC
		LIMIT 1
	`
	var s entity.UserSession
	var revokedAt *time.Time
	err := r.pool.QueryRow(ctx, query, refreshTokenHash, now).Scan(
		&s.ID, &s.UserID, &s.RefreshTokenHash, &s.ExpiresAt, &s.CreatedAt, &revokedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	s.RevokedAt = revokedAt
	return &s, nil
}

func (r *PostgresUserSessionRepository) Revoke(ctx context.Context, id uuid.UUID, at time.Time) error {
	query := `UPDATE user_sessions SET revoked_at = $2 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id, at)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}
	return nil
}


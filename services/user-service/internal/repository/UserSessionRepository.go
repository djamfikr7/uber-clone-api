package repository

import (
	"context"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type UserSessionRepository interface {
	Create(ctx context.Context, session *entity.UserSession) error
	GetActiveByRefreshTokenHash(ctx context.Context, refreshTokenHash string, now time.Time) (*entity.UserSession, error)
	Revoke(ctx context.Context, id uuid.UUID, at time.Time) error
}


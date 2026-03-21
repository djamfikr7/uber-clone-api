package repository

import (
	"context"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type VerificationCodeRepository interface {
	Create(ctx context.Context, code *entity.VerificationCode) error
	GetLatestUnverified(ctx context.Context, phoneNumber, codeType string) (*entity.VerificationCode, error)
	IncrementAttempts(ctx context.Context, id uuid.UUID) error
	MarkVerified(ctx context.Context, id uuid.UUID, at time.Time) error
}


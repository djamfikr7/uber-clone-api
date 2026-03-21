package repository

import (
	"context"

	"github.com/fi/uber-clone/payment-service/internal/domain/entity"
	"github.com/google/uuid"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *entity.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Transaction, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Transaction, error)
	GetByTripID(ctx context.Context, tripID uuid.UUID) (*entity.Transaction, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status entity.TransactionStatus) error
}

type WalletRepository interface {
	Create(ctx context.Context, wallet *entity.Wallet) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*entity.Wallet, error)
	UpdateBalance(ctx context.Context, userID uuid.UUID, newBalance float64) error
}
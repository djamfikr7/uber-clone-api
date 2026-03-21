package entity

import (
	"time"

	"github.com/google/uuid"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed   TransactionStatus = "failed"
	TransactionStatusRefunded TransactionStatus = "refunded"
)

type TransactionType string

const (
	TransactionTypeCharge   TransactionType = "charge"
	TransactionTypePayout  TransactionType = "payout"
	TransactionTypeRefund   TransactionType = "refund"
	TransactionTypeTopUp    TransactionType = "top_up"
)

type Transaction struct {
	ID              uuid.UUID          `json:"id"`
	UserID         uuid.UUID          `json:"user_id"`
	TripID         uuid.UUID          `json:"trip_id"`
	Amount         float64            `json:"amount"`
	Currency       string             `json:"currency"`
	Status         TransactionStatus  `json:"status"`
	Type           TransactionType    `json:"type"`
	Description    string             `json:"description"`
	PaymentMethod  string             `json:"payment_method"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

func NewTransaction(userID, tripID uuid.UUID, amount float64, currency string, transactionType TransactionType, description string) *Transaction {
	now := time.Now()
	return &Transaction{
		ID:           uuid.New(),
		UserID:       userID,
		TripID:       tripID,
		Amount:       amount,
		Currency:     currency,
		Status:       TransactionStatusPending,
		Type:         transactionType,
		Description:  description,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

type Wallet struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Balance   float64  `json:"balance"`
	Currency  string   `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewWallet(userID uuid.UUID, currency string) *Wallet {
	now := time.Now()
	return &Wallet{
		ID:        uuid.New(),
		UserID:    userID,
		Balance:   0.0,
		Currency:  currency,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
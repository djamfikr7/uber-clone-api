package usecase

import (
	"context"
	"errors"

	"github.com/fi/uber-clone/payment-service/internal/domain/entity"
	"github.com/fi/uber-clone/payment-service/internal/repository"
	"github.com/google/uuid"
)

type ChargeRequest struct {
	UserID        string  `json:"user_id"`
	TripID        string  `json:"trip_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	PaymentMethod string  `json:"payment_method"`
}

type ChargeResponse struct {
	TransactionID string  `json:"transaction_id"`
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency"`
	Status       string  `json:"status"`
}

type ChargeUseCase struct {
	transactionRepo repository.TransactionRepository
	walletRepo     repository.WalletRepository
}

func NewChargeUseCase(transactionRepo repository.TransactionRepository, walletRepo repository.WalletRepository) *ChargeUseCase {
	return &ChargeUseCase{
		transactionRepo: transactionRepo,
		walletRepo:     walletRepo,
	}
}

func (uc *ChargeUseCase) Execute(ctx context.Context, req ChargeRequest) (*ChargeResponse, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	tripID, err := uuid.Parse(req.TripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	tx := entity.NewTransaction(userID, tripID, req.Amount, req.Currency, entity.TransactionTypeCharge, "Trip charge")
	tx.PaymentMethod = req.PaymentMethod
	tx.Status = entity.TransactionStatusCompleted

	if err := uc.transactionRepo.Create(ctx, tx); err != nil {
		return nil, err
	}

	return &ChargeResponse{
		TransactionID: tx.ID.String(),
		Amount:       tx.Amount,
		Currency:     tx.Currency,
		Status:       string(tx.Status),
	}, nil
}

type RefundRequest struct {
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason"`
}

type RefundResponse struct {
	TransactionID string  `json:"transaction_id"`
	RefundedAmount float64 `json:"refunded_amount"`
	Status        string  `json:"status"`
}

type RefundUseCase struct {
	transactionRepo repository.TransactionRepository
}

func NewRefundUseCase(transactionRepo repository.TransactionRepository) *RefundUseCase {
	return &RefundUseCase{transactionRepo: transactionRepo}
}

func (uc *RefundUseCase) Execute(ctx context.Context, req RefundRequest) (*RefundResponse, error) {
	txID, err := uuid.Parse(req.TransactionID)
	if err != nil {
		return nil, errors.New("invalid transaction id format")
	}

	tx, err := uc.transactionRepo.GetByID(ctx, txID)
	if err != nil {
		return nil, err
	}
	if tx == nil {
		return nil, errors.New("transaction not found")
	}

	if req.Amount > tx.Amount {
		return nil, errors.New("refund amount exceeds original amount")
	}

	refundTx := entity.NewTransaction(tx.UserID, tx.TripID, req.Amount, tx.Currency, entity.TransactionTypeRefund, "Refund: "+req.Reason)
	refundTx.Status = entity.TransactionStatusCompleted

	if err := uc.transactionRepo.Create(ctx, refundTx); err != nil {
		return nil, err
	}

	if err := uc.transactionRepo.UpdateStatus(ctx, txID, entity.TransactionStatusRefunded); err != nil {
		return nil, err
	}

	return &RefundResponse{
		TransactionID: refundTx.ID.String(),
		RefundedAmount: refundTx.Amount,
		Status:        string(refundTx.Status),
	}, nil
}

type GetWalletRequest struct {
	UserID string `json:"user_id"`
}

type GetWalletResponse struct {
	WalletID string  `json:"wallet_id"`
	UserID  string  `json:"user_id"`
	Balance float64 `json:"balance"`
	Currency string `json:"currency"`
}

type GetWalletUseCase struct {
	walletRepo repository.WalletRepository
}

func NewGetWalletUseCase(walletRepo repository.WalletRepository) *GetWalletUseCase {
	return &GetWalletUseCase{walletRepo: walletRepo}
}

func (uc *GetWalletUseCase) Execute(ctx context.Context, userID string) (*GetWalletResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	wallet, err := uc.walletRepo.GetByUserID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		return nil, errors.New("wallet not found")
	}

	return &GetWalletResponse{
		WalletID: wallet.ID.String(),
		UserID:  wallet.UserID.String(),
		Balance: wallet.Balance,
		Currency: wallet.Currency,
	}, nil
}

type TopUpRequest struct {
	UserID  string  `json:"user_id"`
	Amount  float64 `json:"amount"`
}

type TopUpResponse struct {
	WalletID string  `json:"wallet_id"`
	NewBalance float64 `json:"new_balance"`
}

type TopUpUseCase struct {
	walletRepo repository.WalletRepository
}

func NewTopUpUseCase(walletRepo repository.WalletRepository) *TopUpUseCase {
	return &TopUpUseCase{walletRepo: walletRepo}
}

func (uc *TopUpUseCase) Execute(ctx context.Context, req TopUpRequest) (*TopUpResponse, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	wallet, err := uc.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		return nil, errors.New("wallet not found")
	}

	newBalance := wallet.Balance + req.Amount
	if err := uc.walletRepo.UpdateBalance(ctx, userID, newBalance); err != nil {
		return nil, err
	}

	return &TopUpResponse{
		WalletID: wallet.ID.String(),
		NewBalance: newBalance,
	}, nil
}

type GetTransactionHistoryRequest struct {
	UserID string `json:"user_id"`
}

type GetTransactionHistoryResponse struct {
	Transactions []*entity.Transaction `json:"transactions"`
}

type GetTransactionHistoryUseCase struct {
	transactionRepo repository.TransactionRepository
}

func NewGetTransactionHistoryUseCase(transactionRepo repository.TransactionRepository) *GetTransactionHistoryUseCase {
	return &GetTransactionHistoryUseCase{transactionRepo: transactionRepo}
}

func (uc *GetTransactionHistoryUseCase) Execute(ctx context.Context, userID string) (*GetTransactionHistoryResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	txs, err := uc.transactionRepo.GetByUserID(ctx, uid)
	if err != nil {
		return nil, err
	}

	return &GetTransactionHistoryResponse{
		Transactions: txs,
	}, nil
}

type CreateWalletRequest struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
}

type CreateWalletResponse struct {
	WalletID string `json:"wallet_id"`
	UserID   string `json:"user_id"`
	Balance  float64 `json:"balance"`
	Currency string `json:"currency"`
}

type CreateWalletUseCase struct {
	walletRepo repository.WalletRepository
}

func NewCreateWalletUseCase(walletRepo repository.WalletRepository) *CreateWalletUseCase {
	return &CreateWalletUseCase{walletRepo: walletRepo}
}

func (uc *CreateWalletUseCase) Execute(ctx context.Context, req CreateWalletRequest) (*CreateWalletResponse, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	existing, _ := uc.walletRepo.GetByUserID(ctx, userID)
	if existing != nil {
		return nil, errors.New("wallet already exists for user")
	}

	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	wallet := entity.NewWallet(userID, currency)
	if err := uc.walletRepo.Create(ctx, wallet); err != nil {
		return nil, err
	}

	return &CreateWalletResponse{
		WalletID: wallet.ID.String(),
		UserID:   wallet.UserID.String(),
		Balance:  wallet.Balance,
		Currency: wallet.Currency,
	}, nil
}
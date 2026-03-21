package usecase

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/google/uuid"
)

type SendOtpRequest struct {
	PhoneNumber string `json:"phone_number"`
	Type        string `json:"type"`
}

type SendOtpResponse struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type SendOtpUseCase struct {
	repo repository.VerificationCodeRepository
	ttl  time.Duration
}

func NewSendOtpUseCase(repo repository.VerificationCodeRepository, ttl time.Duration) *SendOtpUseCase {
	return &SendOtpUseCase{repo: repo, ttl: ttl}
}

func (uc *SendOtpUseCase) Execute(ctx context.Context, req SendOtpRequest) (*SendOtpResponse, error) {
	if req.PhoneNumber == "" {
		return nil, fmt.Errorf("phone number is required")
	}
	if req.Type == "" {
		return nil, fmt.Errorf("type is required")
	}

	code, err := generateOtp()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	rec := entity.VerificationCode{
		ID:          uuid.New(),
		PhoneNumber: req.PhoneNumber,
		Code:        code,
		Type:        req.Type,
		Attempts:    0,
		ExpiresAt:   now.Add(uc.ttl),
		CreatedAt:   now,
	}

	if err := uc.repo.Create(ctx, &rec); err != nil {
		return nil, err
	}

	return &SendOtpResponse{Code: code, ExpiresAt: rec.ExpiresAt}, nil
}

func generateOtp() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate otp: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}


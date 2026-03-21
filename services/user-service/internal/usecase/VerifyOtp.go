package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/fi/uber-clone/user-service/internal/repository"
)

type VerifyOtpRequest struct {
	PhoneNumber string    `json:"phone_number"`
	Type        string    `json:"type"`
	Code        string    `json:"code"`
	Now         time.Time `json:"-"`
}

type VerifyOtpUseCase struct {
	repo        repository.VerificationCodeRepository
	maxAttempts int
}

func NewVerifyOtpUseCase(repo repository.VerificationCodeRepository, maxAttempts int) *VerifyOtpUseCase {
	return &VerifyOtpUseCase{repo: repo, maxAttempts: maxAttempts}
}

func (uc *VerifyOtpUseCase) Execute(ctx context.Context, req VerifyOtpRequest) error {
	if req.PhoneNumber == "" {
		return fmt.Errorf("phone number is required")
	}
	if req.Type == "" {
		return fmt.Errorf("type is required")
	}
	if req.Code == "" {
		return fmt.Errorf("code is required")
	}

	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}

	latest, err := uc.repo.GetLatestUnverified(ctx, req.PhoneNumber, req.Type)
	if err != nil {
		return err
	}
	if latest == nil {
		return fmt.Errorf("otp not found")
	}
	if !latest.ExpiresAt.After(now) {
		return fmt.Errorf("otp expired")
	}
	if latest.Attempts >= uc.maxAttempts {
		return fmt.Errorf("too many failed attempts")
	}
	if latest.Code != req.Code {
		_ = uc.repo.IncrementAttempts(ctx, latest.ID)
		return fmt.Errorf("invalid otp")
	}

	if err := uc.repo.MarkVerified(ctx, latest.ID, now); err != nil {
		return err
	}
	return nil
}


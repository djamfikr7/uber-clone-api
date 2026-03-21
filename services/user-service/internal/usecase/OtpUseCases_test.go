package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/google/uuid"
)

type inMemoryOtpRepo struct {
	latestByPhoneType map[string]*entity.VerificationCode
}

func newInMemoryOtpRepo() *inMemoryOtpRepo {
	return &inMemoryOtpRepo{
		latestByPhoneType: map[string]*entity.VerificationCode{},
	}
}

func (r *inMemoryOtpRepo) Create(ctx context.Context, code *entity.VerificationCode) error {
	key := code.PhoneNumber + "|" + code.Type
	copy := *code
	r.latestByPhoneType[key] = &copy
	return nil
}

func (r *inMemoryOtpRepo) GetLatestUnverified(ctx context.Context, phoneNumber, otpType string) (*entity.VerificationCode, error) {
	key := phoneNumber + "|" + otpType
	rec := r.latestByPhoneType[key]
	if rec == nil {
		return nil, nil
	}
	if rec.VerifiedAt != nil {
		return nil, nil
	}
	return rec, nil
}

func (r *inMemoryOtpRepo) IncrementAttempts(ctx context.Context, id uuid.UUID) error {
	for _, rec := range r.latestByPhoneType {
		if rec.ID == id {
			rec.Attempts++
			return nil
		}
	}
	return nil
}

func (r *inMemoryOtpRepo) MarkVerified(ctx context.Context, id uuid.UUID, at time.Time) error {
	for _, rec := range r.latestByPhoneType {
		if rec.ID == id {
			rec.VerifiedAt = &at
			return nil
		}
	}
	return nil
}

func TestSendOtpUseCase_GeneratesSixDigits(t *testing.T) {
	otpRepo := newInMemoryOtpRepo()
	var _ repository.VerificationCodeRepository = otpRepo
	uc := NewSendOtpUseCase(otpRepo, time.Minute*5)

	otp, err := uc.Execute(context.Background(), SendOtpRequest{
		PhoneNumber: "+15550000001",
		Type:        "login",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(otp.Code) != 6 {
		t.Fatalf("expected 6 digit code")
	}
}

func TestVerifyOtpUseCase_AcceptsValidOtp(t *testing.T) {
	otpRepo := newInMemoryOtpRepo()
	now := time.Now()
	rec := entity.VerificationCode{
		ID:          uuid.New(),
		PhoneNumber: "+15550000002",
		Code:        "123456",
		Type:        "login",
		Attempts:    0,
		ExpiresAt:   now.Add(5 * time.Minute),
		CreatedAt:   now,
	}
	_ = otpRepo.Create(context.Background(), &rec)

	uc := NewVerifyOtpUseCase(otpRepo, 3)
	err := uc.Execute(context.Background(), VerifyOtpRequest{
		PhoneNumber: "+15550000002",
		Type:        "login",
		Code:        "123456",
		Now:         now,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	stored, _ := otpRepo.GetLatestUnverified(context.Background(), "+15550000002", "login")
	if stored != nil {
		t.Fatalf("expected otp to be marked verified")
	}
}

func TestVerifyOtpUseCase_RejectsWrongOtpAndIncrementsAttempts(t *testing.T) {
	otpRepo := newInMemoryOtpRepo()
	now := time.Now()
	rec := entity.VerificationCode{
		ID:          uuid.New(),
		PhoneNumber: "+15550000003",
		Code:        "123456",
		Type:        "login",
		Attempts:    0,
		ExpiresAt:   now.Add(5 * time.Minute),
		CreatedAt:   now,
	}
	_ = otpRepo.Create(context.Background(), &rec)

	uc := NewVerifyOtpUseCase(otpRepo, 3)
	err := uc.Execute(context.Background(), VerifyOtpRequest{
		PhoneNumber: "+15550000003",
		Type:        "login",
		Code:        "000000",
		Now:         now,
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	key := "+15550000003|login"
	if otpRepo.latestByPhoneType[key].Attempts != 1 {
		t.Fatalf("expected attempts incremented")
	}
}

func TestVerifyOtpUseCase_RejectsExpiredOtp(t *testing.T) {
	otpRepo := newInMemoryOtpRepo()
	now := time.Now()
	rec := entity.VerificationCode{
		ID:          uuid.New(),
		PhoneNumber: "+15550000004",
		Code:        "123456",
		Type:        "login",
		Attempts:    0,
		ExpiresAt:   now.Add(-1 * time.Second),
		CreatedAt:   now.Add(-10 * time.Minute),
	}
	_ = otpRepo.Create(context.Background(), &rec)

	uc := NewVerifyOtpUseCase(otpRepo, 3)
	err := uc.Execute(context.Background(), VerifyOtpRequest{
		PhoneNumber: "+15550000004",
		Type:        "login",
		Code:        "123456",
		Now:         now,
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

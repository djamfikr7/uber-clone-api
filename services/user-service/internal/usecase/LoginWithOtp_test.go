package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type memUserRepo struct {
	byPhone map[string]*entity.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{byPhone: map[string]*entity.User{}}
}

func (r *memUserRepo) Create(ctx context.Context, user *entity.User) error {
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *memUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	for _, u := range r.byPhone {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}

func (r *memUserRepo) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error) {
	return r.byPhone[phoneNumber], nil
}

func (r *memUserRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	return nil, nil
}

func (r *memUserRepo) Update(ctx context.Context, user *entity.User) error {
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *memUserRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }

type memSessionRepo struct {
	byHash map[string]*entity.UserSession
}

func newMemSessionRepo() *memSessionRepo {
	return &memSessionRepo{byHash: map[string]*entity.UserSession{}}
}

func (r *memSessionRepo) Create(ctx context.Context, session *entity.UserSession) error {
	r.byHash[session.RefreshTokenHash] = session
	return nil
}

func (r *memSessionRepo) GetActiveByRefreshTokenHash(ctx context.Context, refreshTokenHash string, now time.Time) (*entity.UserSession, error) {
	s := r.byHash[refreshTokenHash]
	if s == nil {
		return nil, nil
	}
	if s.RevokedAt != nil {
		return nil, nil
	}
	if !s.ExpiresAt.After(now) {
		return nil, nil
	}
	return s, nil
}

func (r *memSessionRepo) Revoke(ctx context.Context, id uuid.UUID, at time.Time) error {
	for _, s := range r.byHash {
		if s.ID == id {
			s.RevokedAt = &at
			return nil
		}
	}
	return nil
}

func TestLoginWithOtp_IssuesTokensAndCreatesSession(t *testing.T) {
	otpRepo := newInMemoryOtpRepo()
	userRepo := newMemUserRepo()
	sessionRepo := newMemSessionRepo()

	u := entity.NewUser("+15550000010", "Alice")
	_ = userRepo.Create(context.Background(), u)

	now := time.Now()
	vc := entity.VerificationCode{
		ID:          uuid.New(),
		PhoneNumber: u.PhoneNumber,
		Code:        "123456",
		Type:        "login",
		Attempts:    0,
		ExpiresAt:   now.Add(2 * time.Minute),
		CreatedAt:   now,
	}
	_ = otpRepo.Create(context.Background(), &vc)

	verifyUC := NewVerifyOtpUseCase(otpRepo, 3)
	loginUC := NewLoginWithOtpUseCase(verifyUC, userRepo, sessionRepo, "test-secret", 15*time.Minute, 30*24*time.Hour)

	tokens, err := loginUC.Execute(context.Background(), LoginWithOtpRequest{
		PhoneNumber: u.PhoneNumber,
		Type:        "login",
		Code:        "123456",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("expected tokens")
	}
}

func TestRefreshToken_ReturnsNewAccessToken(t *testing.T) {
	sessionRepo := newMemSessionRepo()
	uc := NewRefreshTokenUseCase(sessionRepo, "test-secret", 15*time.Minute)

	refresh := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	hash := hashRefresh(refresh)
	sessionRepo.byHash[hash] = &entity.UserSession{
		ID:               uuid.New(),
		UserID:           uuid.New(),
		RefreshTokenHash: hash,
		ExpiresAt:        time.Now().Add(10 * time.Minute),
		CreatedAt:        time.Now(),
	}

	tokens, err := uc.Execute(context.Background(), RefreshTokenRequest{RefreshToken: refresh})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tokens.AccessToken == "" {
		t.Fatalf("expected access token")
	}
	if tokens.RefreshToken != refresh {
		t.Fatalf("expected same refresh token")
	}
}


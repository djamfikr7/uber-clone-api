package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type LoginWithOtpRequest struct {
	PhoneNumber string `json:"phone_number"`
	Type        string `json:"type"`
	Code        string `json:"code"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type LoginWithOtpUseCase struct {
	verifyOtpUC *VerifyOtpUseCase
	userRepo    repository.UserRepository
	sessionRepo repository.UserSessionRepository

	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewLoginWithOtpUseCase(
	verifyOtpUC *VerifyOtpUseCase,
	userRepo repository.UserRepository,
	sessionRepo repository.UserSessionRepository,
	jwtSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *LoginWithOtpUseCase {
	return &LoginWithOtpUseCase{
		verifyOtpUC: verifyOtpUC,
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtSecret:   []byte(jwtSecret),
		accessTTL:   accessTTL,
		refreshTTL:  refreshTTL,
	}
}

func (uc *LoginWithOtpUseCase) Execute(ctx context.Context, req LoginWithOtpRequest) (*TokenPair, error) {
	if err := uc.verifyOtpUC.Execute(ctx, VerifyOtpRequest{
		PhoneNumber: req.PhoneNumber,
		Type:        req.Type,
		Code:        req.Code,
	}); err != nil {
		return nil, err
	}

	user, err := uc.userRepo.GetByPhoneNumber(ctx, req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	now := time.Now()
	accessToken, expiresIn, err := uc.issueAccessToken(user.ID.String(), now)
	if err != nil {
		return nil, err
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, err
	}

	session := entity.UserSession{
		ID:               uuid.New(),
		UserID:           user.ID,
		RefreshTokenHash: hashToken(refreshToken),
		ExpiresAt:        now.Add(uc.refreshTTL),
		CreatedAt:        now,
	}
	if err := uc.sessionRepo.Create(ctx, &session); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

func (uc *LoginWithOtpUseCase) issueAccessToken(userID string, now time.Time) (string, int64, error) {
	exp := now.Add(uc.accessTTL)
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     exp.Unix(),
		"iat":     now.Unix(),
		"typ":     "access",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(uc.jwtSecret)
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign jwt: %w", err)
	}
	return signed, int64(uc.accessTTL.Seconds()), nil
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("failed to generate refresh token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}


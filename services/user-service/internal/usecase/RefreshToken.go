package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
)

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenUseCase struct {
	sessionRepo repository.UserSessionRepository
	jwtSecret   []byte
	accessTTL   time.Duration
}

func NewRefreshTokenUseCase(sessionRepo repository.UserSessionRepository, jwtSecret string, accessTTL time.Duration) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{sessionRepo: sessionRepo, jwtSecret: []byte(jwtSecret), accessTTL: accessTTL}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, req RefreshTokenRequest) (*TokenPair, error) {
	if req.RefreshToken == "" {
		return nil, fmt.Errorf("refresh token is required")
	}

	now := time.Now()
	hash := hashRefresh(req.RefreshToken)
	session, err := uc.sessionRepo.GetActiveByRefreshTokenHash(ctx, hash, now)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	exp := now.Add(uc.accessTTL)
	claims := jwt.MapClaims{
		"user_id": session.UserID.String(),
		"exp":     exp.Unix(),
		"iat":     now.Unix(),
		"typ":     "access",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := t.SignedString(uc.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign jwt: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: req.RefreshToken,
		ExpiresIn:    int64(uc.accessTTL.Seconds()),
	}, nil
}

func hashRefresh(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}


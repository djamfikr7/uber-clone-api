package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/google/uuid"
)

type GetProfileUseCase struct {
	userRepo repository.UserRepository
}

func NewGetProfileUseCase(userRepo repository.UserRepository) *GetProfileUseCase {
	return &GetProfileUseCase{userRepo: userRepo}
}

type UserProfile struct {
	ID                  uuid.UUID `json:"id"`
	PhoneNumber         string    `json:"phone_number"`
	Email               string    `json:"email"`
	FullName            string    `json:"full_name"`
	ProfilePictureURL    string    `json:"profile_picture_url"`
	PreferredLanguage    string    `json:"preferred_language"`
	PreferredCurrency    string    `json:"preferred_currency"`
	NotificationEnabled  bool      `json:"notification_enabled"`
	MarketingConsent     bool      `json:"marketing_consent"`
	Status              string    `json:"status"`
	EmailVerified       bool      `json:"email_verified"`
	PhoneVerified       bool      `json:"phone_verified"`
	CreatedAt           time.Time `json:"created_at"`
}

func (uc *GetProfileUseCase) Execute(ctx context.Context, userID string) (*UserProfile, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return &UserProfile{
		ID:                  user.ID,
		PhoneNumber:         user.PhoneNumber,
		Email:               user.Email,
		FullName:            user.FullName,
		ProfilePictureURL:    user.ProfilePictureURL,
		PreferredLanguage:    user.PreferredLanguage,
		PreferredCurrency:    user.PreferredCurrency,
		NotificationEnabled: user.NotificationEnabled,
		MarketingConsent:     user.MarketingConsent,
		Status:              string(user.Status),
		EmailVerified:       user.EmailVerified,
		PhoneVerified:       user.PhoneVerified,
		CreatedAt:           user.CreatedAt,
	}, nil
}

type UpdateProfileUseCase struct {
	userRepo repository.UserRepository
}

func NewUpdateProfileUseCase(userRepo repository.UserRepository) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{userRepo: userRepo}
}

type UpdateProfileRequest struct {
	FullName            string `json:"full_name"`
	Email               string `json:"email"`
	PreferredLanguage   string `json:"preferred_language"`
	PreferredCurrency   string `json:"preferred_currency"`
	NotificationEnabled *bool  `json:"notification_enabled"`
	MarketingConsent    *bool  `json:"marketing_consent"`
	ProfilePictureURL   string `json:"profile_picture_url"`
}

func (uc *UpdateProfileUseCase) Execute(ctx context.Context, userID string, req UpdateProfileRequest) (*UserProfile, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.PreferredLanguage != "" {
		user.PreferredLanguage = req.PreferredLanguage
	}
	if req.PreferredCurrency != "" {
		user.PreferredCurrency = req.PreferredCurrency
	}
	if req.NotificationEnabled != nil {
		user.NotificationEnabled = *req.NotificationEnabled
	}
	if req.MarketingConsent != nil {
		user.MarketingConsent = *req.MarketingConsent
	}
	if req.ProfilePictureURL != "" {
		user.ProfilePictureURL = req.ProfilePictureURL
	}
	user.UpdatedAt = time.Now()

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &UserProfile{
		ID:                  user.ID,
		PhoneNumber:         user.PhoneNumber,
		Email:               user.Email,
		FullName:            user.FullName,
		ProfilePictureURL:    user.ProfilePictureURL,
		PreferredLanguage:    user.PreferredLanguage,
		PreferredCurrency:    user.PreferredCurrency,
		NotificationEnabled: user.NotificationEnabled,
		MarketingConsent:     user.MarketingConsent,
		Status:              string(user.Status),
		EmailVerified:       user.EmailVerified,
		PhoneVerified:       user.PhoneVerified,
		CreatedAt:           user.CreatedAt,
	}, nil
}

type DeleteAccountUseCase struct {
	userRepo repository.UserRepository
}

func NewDeleteAccountUseCase(userRepo repository.UserRepository) *DeleteAccountUseCase {
	return &DeleteAccountUseCase{userRepo: userRepo}
}

func (uc *DeleteAccountUseCase) Execute(ctx context.Context, userID string) error {
	id, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id format")
	}

	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	now := time.Now()
	user.Status = entity.UserStatusDeleted
	user.DeletedAt = &now
	user.UpdatedAt = now

	return uc.userRepo.Update(ctx, user)
}
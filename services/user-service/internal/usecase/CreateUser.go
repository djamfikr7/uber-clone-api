package usecase

import (
	"context"
	"errors"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
)

type CreateUserRequest struct {
	PhoneNumber string `json:"phone_number"`
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
}

type CreateUserUseCase struct {
	userRepo repository.UserRepository
}

func NewCreateUserUseCase(userRepo repository.UserRepository) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepo: userRepo,
	}
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, req CreateUserRequest) (*entity.User, error) {
	// 1. Check if user already exists
	existingUser, _ := uc.userRepo.GetByPhoneNumber(ctx, req.PhoneNumber)
	if existingUser != nil {
		return nil, errors.New("user already exists with this phone number")
	}

	// 2. Create new user entity
	user := entity.NewUser(req.PhoneNumber, req.FullName)
	user.Email = req.Email

	// 3. Persist user
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

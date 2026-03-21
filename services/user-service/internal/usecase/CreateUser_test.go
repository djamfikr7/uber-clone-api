package usecase

import (
	"context"
	"testing"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type inMemoryUserRepo struct {
	byPhone map[string]*entity.User
}

func newInMemoryUserRepo() *inMemoryUserRepo {
	return &inMemoryUserRepo{
		byPhone: map[string]*entity.User{},
	}
}

func (r *inMemoryUserRepo) Create(ctx context.Context, user *entity.User) error {
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *inMemoryUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return nil, nil
}

func (r *inMemoryUserRepo) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error) {
	return r.byPhone[phoneNumber], nil
}

func (r *inMemoryUserRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	return nil, nil
}

func (r *inMemoryUserRepo) Update(ctx context.Context, user *entity.User) error {
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *inMemoryUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func TestCreateUserUseCase_Execute_CreatesUser(t *testing.T) {
	repo := newInMemoryUserRepo()
	uc := NewCreateUserUseCase(repo)

	user, err := uc.Execute(context.Background(), CreateUserRequest{
		PhoneNumber: "+15551234567",
		FullName:    "John Doe",
		Email:       "john@example.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user == nil {
		t.Fatalf("expected user, got nil")
	}
	if user.PhoneNumber != "+15551234567" {
		t.Fatalf("expected phone number to match")
	}
	if user.FullName != "John Doe" {
		t.Fatalf("expected full name to match")
	}
	if user.Email != "john@example.com" {
		t.Fatalf("expected email to match")
	}
	if user.ID == uuid.Nil {
		t.Fatalf("expected non-nil id")
	}
}

func TestCreateUserUseCase_Execute_RejectsDuplicatePhoneNumber(t *testing.T) {
	repo := newInMemoryUserRepo()
	repo.byPhone["+15551234567"] = entity.NewUser("+15551234567", "Existing")
	uc := NewCreateUserUseCase(repo)

	_, err := uc.Execute(context.Background(), CreateUserRequest{
		PhoneNumber: "+15551234567",
		FullName:    "John Doe",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}


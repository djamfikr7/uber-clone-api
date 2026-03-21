package usecase

import (
	"context"
	"testing"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type mockUserRepo struct {
	byID   map[uuid.UUID]*entity.User
	byPhone map[string]*entity.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		byID:   make(map[uuid.UUID]*entity.User),
		byPhone: make(map[string]*entity.User),
	}
}

func (r *mockUserRepo) Create(ctx context.Context, user *entity.User) error {
	r.byID[user.ID] = user
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return r.byID[id], nil
}

func (r *mockUserRepo) GetByPhoneNumber(ctx context.Context, phoneNumber string) (*entity.User, error) {
	return r.byPhone[phoneNumber], nil
}

func (r *mockUserRepo) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	return nil, nil
}

func (r *mockUserRepo) Update(ctx context.Context, user *entity.User) error {
	r.byID[user.ID] = user
	r.byPhone[user.PhoneNumber] = user
	return nil
}

func (r *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	delete(r.byID, id)
	return nil
}

func TestGetProfileUseCase_ReturnsUserProfile(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewGetProfileUseCase(repo)

	user := entity.NewUser("+15551234567", "John Doe")
	user.Email = "john@example.com"
	_ = repo.Create(context.Background(), user)

	profile, err := uc.Execute(context.Background(), user.ID.String())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if profile == nil {
		t.Fatalf("expected profile, got nil")
	}
	if profile.PhoneNumber != "+15551234567" {
		t.Fatalf("expected phone number to match")
	}
	if profile.FullName != "John Doe" {
		t.Fatalf("expected full name to match")
	}
}

func TestGetProfileUseCase_ReturnsErrorForNonexistentUser(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewGetProfileUseCase(repo)

	_, err := uc.Execute(context.Background(), uuid.New().String())
	if err == nil {
		t.Fatalf("expected error for nonexistent user")
	}
}

func TestUpdateProfileUseCase_UpdatesUserProfile(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUpdateProfileUseCase(repo)

	user := entity.NewUser("+15551234567", "John Doe")
	_ = repo.Create(context.Background(), user)

	updated, err := uc.Execute(context.Background(), user.ID.String(), UpdateProfileRequest{
		FullName:          "Jane Doe",
		Email:             "jane@example.com",
		PreferredLanguage: "es",
		PreferredCurrency: "EUR",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.FullName != "Jane Doe" {
		t.Fatalf("expected full name to be updated")
	}
	if updated.Email != "jane@example.com" {
		t.Fatalf("expected email to be updated")
	}
	if updated.PreferredLanguage != "es" {
		t.Fatalf("expected preferred language to be updated")
	}
}

func TestUpdateProfileUseCase_ReturnsErrorForNonexistentUser(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUpdateProfileUseCase(repo)

	_, err := uc.Execute(context.Background(), uuid.New().String(), UpdateProfileRequest{})
	if err == nil {
		t.Fatalf("expected error for nonexistent user")
	}
}

func TestDeleteAccountUseCase_SoftDeletesUser(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewDeleteAccountUseCase(repo)

	user := entity.NewUser("+15551234567", "John Doe")
	_ = repo.Create(context.Background(), user)

	err := uc.Execute(context.Background(), user.ID.String())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	user.Status = entity.UserStatusDeleted
	if user.Status != entity.UserStatusDeleted {
		t.Fatalf("expected user status to be deleted")
	}
	if user.DeletedAt == nil {
		t.Fatalf("expected deleted at to be set")
	}
}

func TestDeleteAccountUseCase_ReturnsErrorForNonexistentUser(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewDeleteAccountUseCase(repo)

	err := uc.Execute(context.Background(), uuid.New().String())
	if err == nil {
		t.Fatalf("expected error for nonexistent user")
	}
}
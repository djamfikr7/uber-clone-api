package usecase

import (
	"context"
	"testing"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/google/uuid"
)

type mockAddressRepo struct {
	byID    map[uuid.UUID]*entity.Address
	byUser  map[uuid.UUID][]*entity.Address
}

func newMockAddressRepo() *mockAddressRepo {
	return &mockAddressRepo{
		byID:   make(map[uuid.UUID]*entity.Address),
		byUser: make(map[uuid.UUID][]*entity.Address),
	}
}

func (r *mockAddressRepo) Create(ctx context.Context, address *entity.Address) error {
	r.byID[address.ID] = address
	r.byUser[address.UserID] = append(r.byUser[address.UserID], address)
	return nil
}

func (r *mockAddressRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Address, error) {
	return r.byID[id], nil
}

func (r *mockAddressRepo) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Address, error) {
	return r.byUser[userID], nil
}

func (r *mockAddressRepo) Update(ctx context.Context, address *entity.Address) error {
	r.byID[address.ID] = address
	return nil
}

func (r *mockAddressRepo) Delete(ctx context.Context, id uuid.UUID) error {
	delete(r.byID, id)
	return nil
}

func (r *mockAddressRepo) SetDefault(ctx context.Context, userID, addressID uuid.UUID) error {
	for _, a := range r.byUser[userID] {
		if a.ID == addressID {
			a.IsDefault = true
		} else {
			a.IsDefault = false
		}
	}
	return nil
}

func (r *mockAddressRepo) ClearDefault(ctx context.Context, userID uuid.UUID) error {
	for _, a := range r.byUser[userID] {
		a.IsDefault = false
	}
	return nil
}

func (r *mockAddressRepo) GetDefault(ctx context.Context, userID uuid.UUID) (*entity.Address, error) {
	for _, a := range r.byUser[userID] {
		if a.IsDefault {
			return a, nil
		}
	}
	return nil, nil
}

func TestGetAddressesUseCase_ReturnsUserAddresses(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewGetAddressesUseCase(repo)

	userID := uuid.New()
	addr := entity.NewAddress(userID, "Home", "123 Main St", "SF", "CA", "94102", "USA", 37.7749, -122.4194)
	_ = repo.Create(context.Background(), addr)

	addresses, err := uc.Execute(context.Background(), userID.String())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(addresses) != 1 {
		t.Fatalf("expected 1 address, got %d", len(addresses))
	}
}

func TestGetAddressesUseCase_ReturnsErrorForInvalidUserID(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewGetAddressesUseCase(repo)

	_, err := uc.Execute(context.Background(), "invalid-uuid")
	if err == nil {
		t.Fatalf("expected error for invalid user id")
	}
}

func TestCreateAddressUseCase_CreatesAddress(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewCreateAddressUseCase(repo)

	userID := uuid.New()
	address, err := uc.Execute(context.Background(), userID.String(), CreateAddressRequest{
		Label:      "Home",
		Street:     "123 Main St",
		City:       "SF",
		State:      "CA",
		PostalCode: "94102",
		Country:    "USA",
		Latitude:   37.7749,
		Longitude:  -122.4194,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if address.Label != "Home" {
		t.Fatalf("expected label to match")
	}
}

func TestCreateAddressUseCase_ReturnsErrorForMissingRequiredFields(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewCreateAddressUseCase(repo)

	_, err := uc.Execute(context.Background(), uuid.New().String(), CreateAddressRequest{
		Label: "Home",
	})
	if err == nil {
		t.Fatalf("expected error for missing required fields")
	}
}

func TestUpdateAddressUseCase_UpdatesAddress(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewUpdateAddressUseCase(repo)

	userID := uuid.New()
	addr := entity.NewAddress(userID, "Home", "123 Main St", "SF", "CA", "94102", "USA", 37.7749, -122.4194)
	_ = repo.Create(context.Background(), addr)

	isDefault := true
	updated, err := uc.Execute(context.Background(), userID.String(), addr.ID.String(), UpdateAddressRequest{
		Label:     "Work",
		IsDefault: &isDefault,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Label != "Work" {
		t.Fatalf("expected label to be updated")
	}
}

func TestDeleteAddressUseCase_DeletesAddress(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewDeleteAddressUseCase(repo)

	userID := uuid.New()
	addr := entity.NewAddress(userID, "Home", "123 Main St", "SF", "CA", "94102", "USA", 37.7749, -122.4194)
	_ = repo.Create(context.Background(), addr)

	err := uc.Execute(context.Background(), userID.String(), addr.ID.String())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deleted, _ := repo.GetByID(context.Background(), addr.ID)
	if deleted != nil {
		t.Fatalf("expected address to be deleted")
	}
}

func TestSetDefaultAddressUseCase_SetsDefault(t *testing.T) {
	repo := newMockAddressRepo()
	uc := NewSetDefaultAddressUseCase(repo)

	userID := uuid.New()
	addr1 := entity.NewAddress(userID, "Home", "123 Main St", "SF", "CA", "94102", "USA", 37.7749, -122.4194)
	addr2 := entity.NewAddress(userID, "Work", "456 Oak Ave", "LA", "CA", "90001", "USA", 34.0522, -118.2437)
	_ = repo.Create(context.Background(), addr1)
	_ = repo.Create(context.Background(), addr2)

	err := uc.Execute(context.Background(), userID.String(), addr2.ID.String())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	addr1Updated, _ := repo.GetByID(context.Background(), addr1.ID)
	if addr1Updated.IsDefault {
		t.Fatalf("expected addr1 to no longer be default")
	}

	addr2Updated, _ := repo.GetByID(context.Background(), addr2.ID)
	if !addr2Updated.IsDefault {
		t.Fatalf("expected addr2 to be default")
	}
}
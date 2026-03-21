package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/fi/uber-clone/user-service/internal/domain/entity"
	"github.com/fi/uber-clone/user-service/internal/repository"
	"github.com/google/uuid"
)

type GetAddressesUseCase struct {
	addressRepo repository.AddressRepository
}

func NewGetAddressesUseCase(addressRepo repository.AddressRepository) *GetAddressesUseCase {
	return &GetAddressesUseCase{addressRepo: addressRepo}
}

func (uc *GetAddressesUseCase) Execute(ctx context.Context, userID string) ([]*entity.Address, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	return uc.addressRepo.GetByUserID(ctx, id)
}

type CreateAddressUseCase struct {
	addressRepo repository.AddressRepository
}

func NewCreateAddressUseCase(addressRepo repository.AddressRepository) *CreateAddressUseCase {
	return &CreateAddressUseCase{addressRepo: addressRepo}
}

type CreateAddressRequest struct {
	Label      string  `json:"label"`
	Street     string  `json:"street"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	PostalCode string  `json:"postal_code"`
	Country    string  `json:"country"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	IsDefault  bool    `json:"is_default"`
}

func (uc *CreateAddressUseCase) Execute(ctx context.Context, userID string, req CreateAddressRequest) (*entity.Address, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	if req.Street == "" || req.City == "" || req.Country == "" {
		return nil, errors.New("street, city and country are required")
	}

	address := entity.NewAddress(id, req.Label, req.Street, req.City, req.State, req.PostalCode, req.Country, req.Latitude, req.Longitude)
	address.IsDefault = req.IsDefault

	if req.IsDefault {
		if err := uc.addressRepo.ClearDefault(ctx, id); err != nil {
			return nil, err
		}
	}

	if err := uc.addressRepo.Create(ctx, address); err != nil {
		return nil, err
	}

	return address, nil
}

type UpdateAddressUseCase struct {
	addressRepo repository.AddressRepository
}

func NewUpdateAddressUseCase(addressRepo repository.AddressRepository) *UpdateAddressUseCase {
	return &UpdateAddressUseCase{addressRepo: addressRepo}
}

type UpdateAddressRequest struct {
	Label      string  `json:"label"`
	Street     string  `json:"street"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	PostalCode string  `json:"postal_code"`
	Country    string  `json:"country"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	IsDefault  *bool   `json:"is_default"`
}

func (uc *UpdateAddressUseCase) Execute(ctx context.Context, userID, addressID string, req UpdateAddressRequest) (*entity.Address, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}
	aid, err := uuid.Parse(addressID)
	if err != nil {
		return nil, errors.New("invalid address id format")
	}

	address, err := uc.addressRepo.GetByID(ctx, aid)
	if err != nil {
		return nil, err
	}
	if address == nil {
		return nil, errors.New("address not found")
	}
	if address.UserID != uid {
		return nil, errors.New("address does not belong to user")
	}

	if req.Label != "" {
		address.Label = req.Label
	}
	if req.Street != "" {
		address.Street = req.Street
	}
	if req.City != "" {
		address.City = req.City
	}
	if req.State != "" {
		address.State = req.State
	}
	if req.PostalCode != "" {
		address.PostalCode = req.PostalCode
	}
	if req.Country != "" {
		address.Country = req.Country
	}
	address.Latitude = req.Latitude
	address.Longitude = req.Longitude
	address.UpdatedAt = time.Now()

	if req.IsDefault != nil && *req.IsDefault {
		if err := uc.addressRepo.ClearDefault(ctx, uid); err != nil {
			return nil, err
		}
		address.IsDefault = true
	}

	if err := uc.addressRepo.Update(ctx, address); err != nil {
		return nil, err
	}

	return address, nil
}

type DeleteAddressUseCase struct {
	addressRepo repository.AddressRepository
}

func NewDeleteAddressUseCase(addressRepo repository.AddressRepository) *DeleteAddressUseCase {
	return &DeleteAddressUseCase{addressRepo: addressRepo}
}

func (uc *DeleteAddressUseCase) Execute(ctx context.Context, userID, addressID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id format")
	}
	aid, err := uuid.Parse(addressID)
	if err != nil {
		return errors.New("invalid address id format")
	}

	address, err := uc.addressRepo.GetByID(ctx, aid)
	if err != nil {
		return err
	}
	if address == nil {
		return errors.New("address not found")
	}
	if address.UserID != uid {
		return errors.New("address does not belong to user")
	}

	return uc.addressRepo.Delete(ctx, aid)
}

type SetDefaultAddressUseCase struct {
	addressRepo repository.AddressRepository
}

func NewSetDefaultAddressUseCase(addressRepo repository.AddressRepository) *SetDefaultAddressUseCase {
	return &SetDefaultAddressUseCase{addressRepo: addressRepo}
}

func (uc *SetDefaultAddressUseCase) Execute(ctx context.Context, userID, addressID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return errors.New("invalid user id format")
	}
	aid, err := uuid.Parse(addressID)
	if err != nil {
		return errors.New("invalid address id format")
	}

	address, err := uc.addressRepo.GetByID(ctx, aid)
	if err != nil {
		return err
	}
	if address == nil {
		return errors.New("address not found")
	}
	if address.UserID != uid {
		return errors.New("address does not belong to user")
	}

	return uc.addressRepo.SetDefault(ctx, uid, aid)
}
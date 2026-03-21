package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/fi/uber-clone/driver-service/internal/domain/entity"
	"github.com/fi/uber-clone/driver-service/internal/repository"
	"github.com/google/uuid"
)

type RegisterDriverRequest struct {
	UserID        string `json:"user_id"`
	Email         string `json:"email"`
	FullName      string `json:"full_name"`
	PhoneNumber   string `json:"phone_number"`
	LicenseNumber string `json:"license_number"`
}

type RegisterDriverUseCase struct {
	driverRepo repository.DriverRepository
}

func NewRegisterDriverUseCase(driverRepo repository.DriverRepository) *RegisterDriverUseCase {
	return &RegisterDriverUseCase{driverRepo: driverRepo}
}

func (uc *RegisterDriverUseCase) Execute(ctx context.Context, req RegisterDriverRequest) (*entity.Driver, error) {
	if req.UserID == "" {
		return nil, errors.New("user id is required")
	}
	if req.LicenseNumber == "" {
		return nil, errors.New("license number is required")
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, errors.New("invalid user id format")
	}

	existingDriver, _ := uc.driverRepo.GetByUserID(ctx, userID)
	if existingDriver != nil {
		return nil, errors.New("driver already registered with this user")
	}

	driver := entity.NewDriver(userID, req.Email, req.FullName, req.PhoneNumber)
	driver.LicenseNumber = req.LicenseNumber
	driver.Status = entity.DriverStatusPending

	if err := uc.driverRepo.Create(ctx, driver); err != nil {
		return nil, err
	}

	return driver, nil
}

type ApproveDriverUseCase struct {
	driverRepo repository.DriverRepository
}

func NewApproveDriverUseCase(driverRepo repository.DriverRepository) *ApproveDriverUseCase {
	return &ApproveDriverUseCase{driverRepo: driverRepo}
}

func (uc *ApproveDriverUseCase) Execute(ctx context.Context, driverID string) error {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}

	driver, err := uc.driverRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if driver == nil {
		return errors.New("driver not found")
	}

	driver.Status = entity.DriverStatusApproved
	driver.UpdatedAt = time.Now()

	return uc.driverRepo.Update(ctx, driver)
}

type RejectDriverUseCase struct {
	driverRepo repository.DriverRepository
}

func NewRejectDriverUseCase(driverRepo repository.DriverRepository) *RejectDriverUseCase {
	return &RejectDriverUseCase{driverRepo: driverRepo}
}

func (uc *RejectDriverUseCase) Execute(ctx context.Context, driverID string, reason string) error {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return errors.New("invalid driver id format")
	}

	driver, err := uc.driverRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if driver == nil {
		return errors.New("driver not found")
	}

	driver.Status = entity.DriverStatusRejected
	driver.UpdatedAt = time.Now()

	return uc.driverRepo.Update(ctx, driver)
}

type GetVerificationStatusUseCase struct {
	driverRepo repository.DriverRepository
}

func NewGetVerificationStatusUseCase(driverRepo repository.DriverRepository) *GetVerificationStatusUseCase {
	return &GetVerificationStatusUseCase{driverRepo: driverRepo}
}

func (uc *GetVerificationStatusUseCase) Execute(ctx context.Context, driverID string) (*entity.VerificationStatus, error) {
	id, err := uuid.Parse(driverID)
	if err != nil {
		return nil, errors.New("invalid driver id format")
	}

	driver, err := uc.driverRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if driver == nil {
		return nil, errors.New("driver not found")
	}

	status := &entity.VerificationStatus{
		DriverID:         driver.ID,
		LicenseVerified:  true,
		IdentityVerified: true,
		BackgroundChecked: true,
		VehicleVerified:  false,
	}

	if driver.Status == entity.DriverStatusApproved {
		status.OverallStatus = "approved"
	} else if driver.Status == entity.DriverStatusRejected {
		status.OverallStatus = "rejected"
	} else {
		status.OverallStatus = "pending"
	}

	return status, nil
}
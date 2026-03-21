package usecase

import (
	"context"
	"errors"

	"github.com/fi/uber-clone/trip-service/internal/domain/entity"
	"github.com/fi/uber-clone/trip-service/internal/repository"
	"github.com/google/uuid"
)

type RateTripRequest struct {
	TripID    string `json:"trip_id"`
	RaterID   string `json:"rater_id"`
	RateeID   string `json:"ratee_id"`
	Score     int    `json:"score"`
	Comment   string `json:"comment"`
}

type RateTripUseCase struct {
	ratingRepo repository.RatingRepository
	tripRepo   repository.TripRepository
}

func NewRateTripUseCase(ratingRepo repository.RatingRepository, tripRepo repository.TripRepository) *RateTripUseCase {
	return &RateTripUseCase{ratingRepo: ratingRepo, tripRepo: tripRepo}
}

func (uc *RateTripUseCase) Execute(ctx context.Context, req RateTripRequest) (*entity.Rating, error) {
	tripID, err := uuid.Parse(req.TripID)
	if err != nil {
		return nil, errors.New("invalid trip id format")
	}

	raterID, err := uuid.Parse(req.RaterID)
	if err != nil {
		return nil, errors.New("invalid rater id format")
	}

	rateeID, err := uuid.Parse(req.RateeID)
	if err != nil {
		return nil, errors.New("invalid ratee id format")
	}

	if req.Score < 1 || req.Score > 5 {
		return nil, errors.New("score must be between 1 and 5")
	}

	trip, err := uc.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return nil, err
	}
	if trip == nil {
		return nil, errors.New("trip not found")
	}

	if trip.Status != entity.TripStatusCompleted {
		return nil, errors.New("can only rate completed trips")
	}

	existing, _ := uc.ratingRepo.GetByTripID(ctx, tripID)
	if existing != nil {
		return nil, errors.New("trip already rated")
	}

	rating := entity.NewRating(tripID, raterID, rateeID, req.Score, req.Comment)

	if err := uc.ratingRepo.Create(ctx, rating); err != nil {
		return nil, err
	}

	return rating, nil
}
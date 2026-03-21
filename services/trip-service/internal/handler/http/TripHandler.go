package http

import (
	"net/http"

	"github.com/fi/uber-clone/trip-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type TripHandler struct {
	createTripUC   *usecase.CreateTripUseCase
	confirmTripUC  *usecase.ConfirmTripUseCase
	arrivedTripUC  *usecase.ArrivedTripUseCase
	startTripUC    *usecase.StartTripUseCase
	completeTripUC *usecase.CompleteTripUseCase
	cancelTripUC   *usecase.CancelTripUseCase
	getTripUC      *usecase.GetTripUseCase
	getUserTripsUC *usecase.GetUserTripsUseCase
	getDriverTripsUC *usecase.GetDriverTripsUseCase
	rateTripUC     *usecase.RateTripUseCase
}

func NewTripHandler(
	createTripUC *usecase.CreateTripUseCase,
	confirmTripUC *usecase.ConfirmTripUseCase,
	arrivedTripUC *usecase.ArrivedTripUseCase,
	startTripUC *usecase.StartTripUseCase,
	completeTripUC *usecase.CompleteTripUseCase,
	cancelTripUC *usecase.CancelTripUseCase,
	getTripUC *usecase.GetTripUseCase,
	getUserTripsUC *usecase.GetUserTripsUseCase,
	getDriverTripsUC *usecase.GetDriverTripsUseCase,
	rateTripUC *usecase.RateTripUseCase,
) *TripHandler {
	return &TripHandler{
		createTripUC:   createTripUC,
		confirmTripUC:  confirmTripUC,
		arrivedTripUC:  arrivedTripUC,
		startTripUC:    startTripUC,
		completeTripUC: completeTripUC,
		cancelTripUC:   cancelTripUC,
		getTripUC:      getTripUC,
		getUserTripsUC: getUserTripsUC,
		getDriverTripsUC: getDriverTripsUC,
		rateTripUC:     rateTripUC,
	}
}

func (h *TripHandler) CreateTrip(c *gin.Context) {
	var req usecase.CreateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip, err := h.createTripUC.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, trip)
}

func (h *TripHandler) ConfirmTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	var req usecase.ConfirmTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip, err := h.confirmTripUC.Execute(c.Request.Context(), tripID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

func (h *TripHandler) ArrivedTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	trip, err := h.arrivedTripUC.Execute(c.Request.Context(), tripID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

type startTripBody struct {
	OTP string `json:"otp"`
}

func (h *TripHandler) StartTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	var body startTripBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip, err := h.startTripUC.Execute(c.Request.Context(), tripID, body.OTP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

type completeTripBody struct {
	FinalFare      float64 `json:"final_fare"`
	DistanceKm     float64 `json:"distance_km"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (h *TripHandler) CompleteTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	var body completeTripBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip, err := h.completeTripUC.Execute(c.Request.Context(), tripID, body.FinalFare, body.DistanceKm, body.DurationMinutes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

type cancelTripBody struct {
	Reason string `json:"reason"`
}

func (h *TripHandler) CancelTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	var body cancelTripBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip, err := h.cancelTripUC.Execute(c.Request.Context(), tripID, body.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

func (h *TripHandler) GetTrip(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "trip id is required"})
		return
	}

	trip, err := h.getTripUC.Execute(c.Request.Context(), tripID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trip)
}

func (h *TripHandler) GetUserTrips(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	trips, err := h.getUserTripsUC.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trips)
}

func (h *TripHandler) GetDriverTrips(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	trips, err := h.getDriverTripsUC.Execute(c.Request.Context(), driverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trips)
}

func (h *TripHandler) RateTrip(c *gin.Context) {
	var req usecase.RateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rating, err := h.rateTripUC.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, rating)
}
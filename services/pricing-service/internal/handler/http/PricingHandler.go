package http

import (
	"net/http"

	"github.com/fi/uber-clone/pricing-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type PricingHandler struct {
	calculateFareUC *usecase.CalculateFareUseCase
	getEstimateUC  *usecase.GetEstimateUseCase
	getSurgeUC     *usecase.GetSurgeMultiplierUseCase
}

func NewPricingHandler(
	calculateFareUC *usecase.CalculateFareUseCase,
	getEstimateUC *usecase.GetEstimateUseCase,
	getSurgeUC *usecase.GetSurgeMultiplierUseCase,
) *PricingHandler {
	return &PricingHandler{
		calculateFareUC: calculateFareUC,
		getEstimateUC:  getEstimateUC,
		getSurgeUC:     getSurgeUC,
	}
}

func (h *PricingHandler) CalculateFare(c *gin.Context) {
	var req usecase.CalculateFareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.calculateFareUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PricingHandler) GetEstimate(c *gin.Context) {
	var req usecase.GetEstimateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.getEstimateUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *PricingHandler) GetSurgeMultiplier(c *gin.Context) {
	zoneID := c.Query("zone_id")
	if zoneID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "zone_id is required"})
		return
	}

	multiplier := h.getSurgeUC.Execute(zoneID)

	c.JSON(http.StatusOK, gin.H{
		"zone_id":    zoneID,
		"multiplier": multiplier,
	})
}
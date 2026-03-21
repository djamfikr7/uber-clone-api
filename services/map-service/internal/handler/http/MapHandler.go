package http

import (
	"net/http"

	"github.com/fi/uber-clone/map-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type MapHandler struct {
	geocodeUC        *usecase.GeocodeUseCase
	reverseGeocodeUC *usecase.ReverseGeocodeUseCase
	calculateRouteUC *usecase.CalculateRouteUseCase
	distanceMatrixUC *usecase.GetDistanceMatrixUseCase
}

func NewMapHandler(
	geocode *usecase.GeocodeUseCase,
	reverseGeocode *usecase.ReverseGeocodeUseCase,
	calculateRoute *usecase.CalculateRouteUseCase,
	distanceMatrix *usecase.GetDistanceMatrixUseCase,
) *MapHandler {
	return &MapHandler{
		geocodeUC:        geocode,
		reverseGeocodeUC: reverseGeocode,
		calculateRouteUC: calculateRoute,
		distanceMatrixUC: distanceMatrix,
	}
}

func (h *MapHandler) Geocode(c *gin.Context) {
	var req usecase.GeocodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.geocodeUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MapHandler) ReverseGeocode(c *gin.Context) {
	var req usecase.ReverseGeocodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.reverseGeocodeUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MapHandler) CalculateRoute(c *gin.Context) {
	var req usecase.CalculateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.calculateRouteUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *MapHandler) GetDistanceMatrix(c *gin.Context) {
	var req usecase.GetDistanceMatrixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.distanceMatrixUC.Execute(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

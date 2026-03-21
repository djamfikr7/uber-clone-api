package http

import (
	"net/http"

	"github.com/fi/uber-clone/driver-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type DriverHandler struct {
	registerDriverUC     *usecase.RegisterDriverUseCase
	approveDriverUC      *usecase.ApproveDriverUseCase
	rejectDriverUC       *usecase.RejectDriverUseCase
	getVerificationUC    *usecase.GetVerificationStatusUseCase
	addVehicleUC         *usecase.AddVehicleUseCase
	updateVehicleUC      *usecase.UpdateVehicleUseCase
	setPrimaryVehicleUC  *usecase.SetPrimaryVehicleUseCase
	getDriverVehiclesUC  *usecase.GetDriverVehiclesUseCase
	goOnlineUC           *usecase.GoOnlineUseCase
	goOfflineUC          *usecase.GoOfflineUseCase
	updateLocationUC     *usecase.UpdateLocationUseCase
	getNearbyDriversUC   *usecase.GetNearbyDriversUseCase
}

func NewDriverHandler(
	registerDriverUC *usecase.RegisterDriverUseCase,
	approveDriverUC *usecase.ApproveDriverUseCase,
	rejectDriverUC *usecase.RejectDriverUseCase,
	getVerificationUC *usecase.GetVerificationStatusUseCase,
	addVehicleUC *usecase.AddVehicleUseCase,
	updateVehicleUC *usecase.UpdateVehicleUseCase,
	setPrimaryVehicleUC *usecase.SetPrimaryVehicleUseCase,
	getDriverVehiclesUC *usecase.GetDriverVehiclesUseCase,
	goOnlineUC *usecase.GoOnlineUseCase,
	goOfflineUC *usecase.GoOfflineUseCase,
	updateLocationUC *usecase.UpdateLocationUseCase,
	getNearbyDriversUC *usecase.GetNearbyDriversUseCase,
) *DriverHandler {
	return &DriverHandler{
		registerDriverUC:     registerDriverUC,
		approveDriverUC:      approveDriverUC,
		rejectDriverUC:       rejectDriverUC,
		getVerificationUC:    getVerificationUC,
		addVehicleUC:         addVehicleUC,
		updateVehicleUC:      updateVehicleUC,
		setPrimaryVehicleUC:  setPrimaryVehicleUC,
		getDriverVehiclesUC:  getDriverVehiclesUC,
		goOnlineUC:           goOnlineUC,
		goOfflineUC:          goOfflineUC,
		updateLocationUC:     updateLocationUC,
		getNearbyDriversUC:   getNearbyDriversUC,
	}
}

func (h *DriverHandler) RegisterDriver(c *gin.Context) {
	var req usecase.RegisterDriverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	driver, err := h.registerDriverUC.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, driver)
}

func (h *DriverHandler) ApproveDriver(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	err := h.approveDriverUC.Execute(c.Request.Context(), driverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "driver approved successfully"})
}

func (h *DriverHandler) RejectDriver(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.rejectDriverUC.Execute(c.Request.Context(), driverID, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "driver rejected"})
}

func (h *DriverHandler) GetVerificationStatus(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	status, err := h.getVerificationUC.Execute(c.Request.Context(), driverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

func (h *DriverHandler) AddVehicle(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	var req usecase.AddVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vehicle, err := h.addVehicleUC.Execute(c.Request.Context(), driverID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, vehicle)
}

func (h *DriverHandler) UpdateVehicle(c *gin.Context) {
	driverID := c.Param("driverId")
	vehicleID := c.Param("vehicleId")
	if driverID == "" || vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id and vehicle id are required"})
		return
	}

	var req usecase.UpdateVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vehicle, err := h.updateVehicleUC.Execute(c.Request.Context(), driverID, vehicleID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vehicle)
}

func (h *DriverHandler) SetPrimaryVehicle(c *gin.Context) {
	driverID := c.Param("driverId")
	vehicleID := c.Param("vehicleId")
	if driverID == "" || vehicleID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id and vehicle id are required"})
		return
	}

	err := h.setPrimaryVehicleUC.Execute(c.Request.Context(), driverID, vehicleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "primary vehicle set"})
}

func (h *DriverHandler) GetDriverVehicles(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	vehicles, err := h.getDriverVehiclesUC.Execute(c.Request.Context(), driverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vehicles)
}

func (h *DriverHandler) GoOnline(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	var req usecase.GoOnlineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.goOnlineUC.Execute(c.Request.Context(), driverID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "driver is online"})
}

func (h *DriverHandler) GoOffline(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	err := h.goOfflineUC.Execute(c.Request.Context(), driverID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "driver is offline"})
}

func (h *DriverHandler) UpdateLocation(c *gin.Context) {
	driverID := c.Param("driverId")
	if driverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "driver id is required"})
		return
	}

	var req usecase.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.updateLocationUC.Execute(c.Request.Context(), driverID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "location updated"})
}

func (h *DriverHandler) GetNearbyDrivers(c *gin.Context) {
	var req struct {
		Latitude  float64 `form:"latitude" binding:"required"`
		Longitude float64 `form:"longitude" binding:"required"`
		RadiusKm  float64 `form:"radius_km"`
		VehicleType string `form:"vehicle_type"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RadiusKm == 0 {
		req.RadiusKm = 5.0
	}

	drivers, err := h.getNearbyDriversUC.Execute(c.Request.Context(), req.Latitude, req.Longitude, req.RadiusKm, req.VehicleType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, drivers)
}
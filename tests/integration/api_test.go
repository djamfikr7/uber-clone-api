package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	return r
}

func TestHealthEndpoint(t *testing.T) {
	r := setupTestRouter()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}
}

func TestAuthOtpSendEndpoint(t *testing.T) {
	r := setupTestRouter()
	r.POST("/api/v1/auth/otp/send", func(c *gin.Context) {
		var req struct {
			PhoneNumber string `json:"phone_number"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.PhoneNumber == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "phone number is required"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "OTP sent successfully"})
	})

	body := bytes.NewBufferString(`{"phone_number": "+1234567890"}`)
	req, _ := http.NewRequest("POST", "/api/v1/auth/otp/send", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestAuthOtpVerifyEndpoint(t *testing.T) {
	r := setupTestRouter()
	r.POST("/api/v1/auth/otp/verify", func(c *gin.Context) {
		var req struct {
			PhoneNumber string `json:"phone_number"`
			Code        string `json:"code"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.PhoneNumber == "" || req.Code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "phone number and code are required"})
			return
		}
		if req.Code != "123456" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid otp"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"access_token":  "test_access_token",
			"refresh_token": "test_refresh_token",
			"expires_in":    900,
		})
	})

	body := bytes.NewBufferString(`{"phone_number": "+1234567890", "code": "123456"}`)
	req, _ := http.NewRequest("POST", "/api/v1/auth/otp/verify", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["access_token"] != "test_access_token" {
		t.Errorf("Expected access_token in response")
	}
}

func TestPricingCalculateEndpoint(t *testing.T) {
	r := setupTestRouter()
	r.POST("/api/v1/pricing/calculate", func(c *gin.Context) {
		var req struct {
			VehicleType     string  `json:"vehicle_type"`
			DistanceKm      float64 `json:"distance_km"`
			DurationMinutes int     `json:"duration_minutes"`
			SurgeMultiplier float64 `json:"surge_multiplier"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		baseFare := 2.50
		perKmRate := 1.20
		perMinRate := 0.20

		distanceFare := req.DistanceKm * perKmRate
		timeFare := float64(req.DurationMinutes) * perMinRate
		total := (baseFare + distanceFare + timeFare) * req.SurgeMultiplier

		c.JSON(http.StatusOK, gin.H{
			"vehicle_type":       req.VehicleType,
			"estimated_distance": req.DistanceKm,
			"estimated_total":    total,
		})
	})

	body := bytes.NewBufferString(`{"vehicle_type": "economy", "distance_km": 5.0, "duration_minutes": 15, "surge_multiplier": 1.0}`)
	req, _ := http.NewRequest("POST", "/api/v1/pricing/calculate", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if response["vehicle_type"] != "economy" {
		t.Errorf("Expected vehicle_type 'economy', got '%v'", response["vehicle_type"])
	}
}

func TestTripStateMachine(t *testing.T) {
	r := setupTestRouter()

	tripStatus := "requested"

	r.POST("/api/v1/trips/:tripId/confirm", func(c *gin.Context) {
		if tripStatus != "requested" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state transition"})
			return
		}
		tripStatus = "confirmed"
		c.JSON(http.StatusOK, gin.H{"status": tripStatus})
	})

	r.POST("/api/v1/trips/:tripId/start", func(c *gin.Context) {
		if tripStatus != "confirmed" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state transition"})
			return
		}
		tripStatus = "started"
		c.JSON(http.StatusOK, gin.H{"status": tripStatus})
	})

	r.POST("/api/v1/trips/:tripId/complete", func(c *gin.Context) {
		if tripStatus != "started" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state transition"})
			return
		}
		tripStatus = "completed"
		c.JSON(http.StatusOK, gin.H{"status": tripStatus})
	})

	req1, _ := http.NewRequest("POST", "/api/v1/trips/trip123/confirm", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Errorf("Confirm: Expected status 200, got %d", w1.Code)
	}

	req2, _ := http.NewRequest("POST", "/api/v1/trips/trip123/start", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Errorf("Start: Expected status 200, got %d", w2.Code)
	}

	req3, _ := http.NewRequest("POST", "/api/v1/trips/trip123/complete", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Errorf("Complete: Expected status 200, got %d", w3.Code)
	}
}

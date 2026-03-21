package http

import (
	"net/http"

	"github.com/fi/uber-clone/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	sendOtpUC    *usecase.SendOtpUseCase
	loginWithOtp *usecase.LoginWithOtpUseCase
	refreshUC    *usecase.RefreshTokenUseCase
}

func NewAuthHandler(sendOtpUC *usecase.SendOtpUseCase, loginWithOtp *usecase.LoginWithOtpUseCase, refreshUC *usecase.RefreshTokenUseCase) *AuthHandler {
	return &AuthHandler{sendOtpUC: sendOtpUC, loginWithOtp: loginWithOtp, refreshUC: refreshUC}
}

func (h *AuthHandler) SendOtp(c *gin.Context) {
	var req usecase.SendOtpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.sendOtpUC.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

type verifyOtpBody struct {
	PhoneNumber string `json:"phone_number"`
	Type        string `json:"type"`
	Code        string `json:"code"`
}

func (h *AuthHandler) VerifyOtp(c *gin.Context) {
	var body verifyOtpBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.loginWithOtp.Execute(c.Request.Context(), usecase.LoginWithOtpRequest{
		PhoneNumber: body.PhoneNumber,
		Type:        body.Type,
		Code:        body.Code,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

type refreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var body refreshBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tokens, err := h.refreshUC.Execute(c.Request.Context(), usecase.RefreshTokenRequest{
		RefreshToken: body.RefreshToken,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tokens)
}

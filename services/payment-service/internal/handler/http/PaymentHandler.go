package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct{}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

func (h *PaymentHandler) Charge(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "charge endpoint"})
}

func (h *PaymentHandler) Refund(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "refund endpoint"})
}

func (h *PaymentHandler) GetWallet(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "get wallet endpoint"})
}

func (h *PaymentHandler) TopUp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "top up endpoint"})
}

func (h *PaymentHandler) GetTransactionHistory(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "transaction history endpoint"})
}

func (h *PaymentHandler) CreateWallet(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "create wallet endpoint"})
}
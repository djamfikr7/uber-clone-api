package main

import (
	"log"
	"os"

	paymentHandler "github.com/fi/uber-clone/payment-service/internal/handler/http"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	handler := paymentHandler.NewPaymentHandler()

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		payments := api.Group("/payments")
		{
			payments.POST("/charge", handler.Charge)
			payments.POST("/refund", handler.Refund)
			payments.GET("/wallet/:userId", handler.GetWallet)
			payments.POST("/wallet/topup", handler.TopUp)
			payments.GET("/transactions/:userId", handler.GetTransactionHistory)
			payments.POST("/wallet", handler.CreateWallet)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8005"
	}

	log.Printf("Payment Service started on :%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

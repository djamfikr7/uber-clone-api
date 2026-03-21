package main

import (
	"log"
	"os"

	notificationHandler "github.com/fi/uber-clone/notification-service/internal/handler/http"
	"github.com/fi/uber-clone/notification-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	sendOTPUC := usecase.NewSendOTPUseCase()
	sendNotificationUC := usecase.NewSendNotificationUseCase()
	sendTripNotificationUC := usecase.NewSendTripNotificationUseCase()
	sendEmailUC := usecase.NewSendEmailUseCase()
	sendPushUC := usecase.NewSendPushNotificationUseCase()
	broadcastUC := usecase.NewBroadcastUseCase()

	handler := notificationHandler.NewNotificationHandler(
		sendOTPUC,
		sendNotificationUC,
		sendTripNotificationUC,
		sendEmailUC,
		sendPushUC,
		broadcastUC,
	)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		notifications := api.Group("/notifications")
		{
			notifications.POST("/otp", handler.SendOTP)
			notifications.POST("/send", handler.SendNotification)
			notifications.POST("/trip", handler.SendTripNotification)
			notifications.POST("/email", handler.SendEmail)
			notifications.POST("/push", handler.SendPushNotification)
			notifications.POST("/broadcast", handler.Broadcast)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8006"
	}

	log.Printf("Notification Service started on :%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

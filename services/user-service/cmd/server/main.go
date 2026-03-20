package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/djamfikr7/uber-clone-api/services/user-service/internal/handler"
	"github.com/djamfikr7/uber-clone-api/services/user-service/internal/repository"
	"github.com/djamfikr7/uber-clone-api/services/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://uber_user:uber_password@localhost:5432/uber_clone"
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	userRepo := repository.NewPostgresUserRepository(pool)
	verificationCodeRepo := repository.NewPostgresVerificationCodeRepository(pool)
	sessionRepo := repository.NewPostgresUserSessionRepository(pool)
	addressRepo := repository.NewPostgresAddressRepository(pool)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret"
	}

	createUserUC := usecase.NewCreateUserUseCase(userRepo)
	getProfileUC := usecase.NewGetProfileUseCase(userRepo)
	updateProfileUC := usecase.NewUpdateProfileUseCase(userRepo)
	deleteAccountUC := usecase.NewDeleteAccountUseCase(userRepo)

	getAddressesUC := usecase.NewGetAddressesUseCase(addressRepo)
	createAddressUC := usecase.NewCreateAddressUseCase(addressRepo)
	updateAddressUC := usecase.NewUpdateAddressUseCase(addressRepo)
	deleteAddressUC := usecase.NewDeleteAddressUseCase(addressRepo)
	setDefaultAddressUC := usecase.NewSetDefaultAddressUseCase(addressRepo)

	userHandler := handler.NewUserHandler(
		createUserUC,
		getProfileUC,
		updateProfileUC,
		deleteAccountUC,
		getAddressesUC,
		createAddressUC,
		updateAddressUC,
		deleteAddressUC,
		setDefaultAddressUC,
	)

	sendOtpUC := usecase.NewSendOtpUseCase(verificationCodeRepo, 5*time.Minute)
	verifyOtpUC := usecase.NewVerifyOtpUseCase(verificationCodeRepo, 3)
	loginUC := usecase.NewLoginWithOtpUseCase(verifyOtpUC, userRepo, sessionRepo, jwtSecret, 15*time.Minute, 30*24*time.Hour)
	refreshUC := usecase.NewRefreshTokenUseCase(sessionRepo, jwtSecret, 15*time.Minute)
	authHandler := handler.NewAuthHandler(sendOtpUC, loginUC, refreshUC)

	router := gin.Default()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := router.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("/", userHandler.CreateUser)
			users.GET("/:userId", userHandler.GetProfile)
			users.PUT("/:userId", userHandler.UpdateProfile)
			users.DELETE("/:userId", userHandler.DeleteAccount)

			users.GET("/:userId/addresses", userHandler.GetAddresses)
			users.POST("/:userId/addresses", userHandler.CreateAddress)
			users.PUT("/:userId/addresses/:addressId", userHandler.UpdateAddress)
			users.DELETE("/:userId/addresses/:addressId", userHandler.DeleteAddress)
			users.PUT("/:userId/addresses/:addressId/default", userHandler.SetDefaultAddress)
		}

		auth := api.Group("/auth")
		{
			auth.POST("/otp/send", authHandler.SendOtp)
			auth.POST("/otp/verify", authHandler.VerifyOtp)
			auth.POST("/refresh", authHandler.Refresh)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("User Service started on :%s\n", port)

	<-ctx.Done()
	stop()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}

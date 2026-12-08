// Command user is SecuredWhisker's Go/Gin "user" micro-service: user
// accounts, JWT authentication, RSA based secret exchange, friendships,
// real-time WebSocket message relay, encrypted message storage and push
// notification subscriptions.
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"securedWhisker/back/internal/auth"
	"securedWhisker/back/internal/cache"
	"securedWhisker/back/internal/config"
	"securedWhisker/back/internal/cryptoutil"
	"securedWhisker/back/internal/database"
	"securedWhisker/back/internal/httpapi"
	"securedWhisker/back/internal/logging"
	"securedWhisker/back/internal/middleware"
	"securedWhisker/back/internal/repository"
	"securedWhisker/back/internal/wsrelay"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.AppEnv, cfg.LogLevel)
	logger.WithField("config", cfg.String()).Info("Starting SecuredWhisker user service")

	rsaService, err := cryptoutil.LoadOrGenerate(cfg.KeysDir)
	if err != nil {
		logger.WithError(err).Fatal("Unable to load or generate RSA key pair")
	}
	logger.WithField("keysDir", cfg.KeysDir).Info("RSA key pair ready")

	db, err := database.Connect(cfg.DatabaseURL, logger)
	if err != nil {
		logger.WithError(err).Fatal("Unable to connect to database")
	}
	logger.Info("Database connection established and schema migrated")

	jwtService, err := auth.NewJWTService(cfg.JWTPrivateKeyPath, cfg.JWTPublicKeyPath, cfg.JWTPassphrase, cfg.JWTTokenTTL)
	if err != nil {
		logger.WithError(err).WithFields(logrus.Fields{
			"private_key": cfg.JWTPrivateKeyPath,
			"public_key":  cfg.JWTPublicKeyPath,
		}).Fatal("Unable to load or generate JWT RSA keypair (JWT_SECRET_KEY/JWT_PUBLIC_KEY)")
	}
	logger.WithField("private_key", cfg.JWTPrivateKeyPath).Info("JWT RSA keypair ready")

	wsHub := wsrelay.NewHub()
	go wsHub.Run()
	logger.Info("WebSocket message relay hub started")

	deps := &httpapi.Dependencies{
		Config: cfg,
		Logger: logger,
		DB:     db,

		UserRepo:         repository.NewUserRepository(db),
		FriendshipRepo:   repository.NewFriendshipRepository(db),
		MessageRepo:      repository.NewMessageRegisterRepository(db),
		SubscriptionRepo: repository.NewUserNotificationSubscriptionRepository(db),

		JWTService: jwtService,
		RSAService: rsaService,
		Cache:      cache.NewTTLCache(),
		WSHub:      wsHub,
	}

	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.Recovery(logger))
	router.Use(middleware.RequestLogger(logger))
	router.Use(middleware.CORS(cfg.CORSAllowOrigin))

	httpapi.RegisterRoutes(router, deps)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.WithField("port", cfg.AppPort).Info("HTTP server listening")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("HTTP server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("Error during server shutdown")
	}
	logger.Info("Server stopped")
}

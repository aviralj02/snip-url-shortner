package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"url-shortner/internal/config"
	"url-shortner/internal/controllers"
	"url-shortner/internal/database"
	"url-shortner/internal/repositories"
	"url-shortner/internal/server"
	"url-shortner/internal/services"
	"url-shortner/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	cfg := config.New()

	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	db, err := database.New(cfg, log)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	// Auth
	userRepo := repositories.NewUserRepository(db)
	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret)
	authCtrl := controllers.NewAuthController(authSvc, cfg.CookieSecure)

	// URLs
	urlRepo := repositories.NewURLRepository(db)
	urlSvc := services.NewURLService(urlRepo)
	urlCtrl := controllers.NewURLController(urlSvc)

	srv := server.New(server.Params{
		Config:         cfg,
		Log:            log,
		AuthService:    authSvc,
		AuthController: authCtrl,
		URLController:  urlCtrl,
	})

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown error", zap.Error(err))
	}

	log.Info("server stopped")
}

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mmaglione1/geekit/backend/internal/config"
	"github.com/mmaglione1/geekit/backend/internal/database"
	"github.com/mmaglione1/geekit/backend/internal/httpapi"
	"github.com/mmaglione1/geekit/backend/internal/repository"
	"github.com/mmaglione1/geekit/backend/internal/router"
	"github.com/mmaglione1/geekit/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := run(logger); err != nil {
		logger.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Contexto raíz que se cancela cuando llega SIGINT (Ctrl+C) o SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}
	logger.Info("database connected and migrations applied")

	userRepo := repository.NewUserRepository(pool)
	jwtService := service.NewJWTService(cfg.JWTSecret, cfg.JWTAccessTTL)
	authService := service.NewAuthService(userRepo, jwtService)
	userService := service.NewUserService(userRepo, jwtService)

	handler := router.New(router.Dependencies{
		Logger:        logger,
		Pinger:        pool,
		AllowedOrigin: cfg.FrontendOrigin,
		Auth:          authService,
		Users:         userService,
		ParseToken: func(tokenString string) (httpapi.AuthInfo, error) {
			claims, err := jwtService.ParseAccessToken(tokenString)
			if err != nil {
				return httpapi.AuthInfo{}, err
			}
			return httpapi.AuthInfo{
				UserID:    claims.UserID,
				Role:      claims.Role,
				IsNewUser: claims.IsNewUser,
			}, nil
		},
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutting down gracefully")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

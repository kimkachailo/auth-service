package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/kimkachailo/auth-service/internal/api"
	"github.com/kimkachailo/auth-service/internal/config"
	"github.com/kimkachailo/auth-service/internal/database"
	"github.com/kimkachailo/auth-service/internal/repository"
	"github.com/kimkachailo/auth-service/internal/server"
	"github.com/kimkachailo/auth-service/internal/service"
)

func Run() error {
	cfg, err := config.Init()
	if err != nil {
		return err
	}
	pool, err := database.New(&cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	userRepo := repository.NewUserPostgresRepo(pool)
	sessionRepo := repository.NewSessionPostgresRepo(pool, cfg.Auth.TTL)
	authService := service.NewAuthService(userRepo, sessionRepo)
	handler := api.NewHandler(authService)
	srv := server.New(cfg.HTTP, handler.Routes())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	slog.Info("starting server", "addr", cfg.HTTP.Addr)
	serveErr := make(chan error, 1)
	go func() {
		if err := srv.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		slog.Info("received stop signal")
		stop()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer shutdownCancel()
		if err := srv.Stop(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		slog.Info("server shut down")
	}
	return nil
}

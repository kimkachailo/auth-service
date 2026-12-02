package app

import (
	"log/slog"
	"net/http"

	"github.com/kimkachailo/auth-service/internal/config"
	myhttp "github.com/kimkachailo/auth-service/internal/http"
	"github.com/kimkachailo/auth-service/internal/service"
	"github.com/kimkachailo/auth-service/internal/storage"
)

func Run(db *storage.Database) error {
	cfg, err := config.Init()
	if err != nil {
		return err
	}
	loginService := service.NewLoginService(db, cfg.Auth.TTL)
	handler := myhttp.NewRouter(db, loginService)
	slog.Info("starting server", "addr", cfg.HTTP.Addr)
	return http.ListenAndServe(cfg.HTTP.Addr, handler)
}

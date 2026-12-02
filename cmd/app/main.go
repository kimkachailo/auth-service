package main

import (
	"log/slog"
	"os"

	"github.com/kimkachailo/auth-service/internal/app"
	"github.com/kimkachailo/auth-service/internal/storage"
)

func main() {
	db := storage.NewDatabase()
	if err := app.Run(db); err != nil {
		slog.Error("application failed", "err", err)
		os.Exit(1)
	}
}

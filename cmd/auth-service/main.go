package main

import (
	"log/slog"
	"os"

	"github.com/kimkachailo/auth-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		slog.Error("application failed", "err", err)
		os.Exit(1)
	}
}

package main

import (
	"github.com/kimkachailo/auth-service/internal/app"
	"github.com/kimkachailo/auth-service/internal/storage"
)

func main() {
	db := storage.NewDatabase()
	app.RunServer(db)
}

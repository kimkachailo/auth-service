package app

import (
	"log"
	"net/http"

	myhttp "github.com/kimkachailo/auth-service/internal/http"
	"github.com/kimkachailo/auth-service/internal/storage"
)

func RunServer(db *storage.Database) {
	handler := myhttp.LogRequests(myhttp.NewRouter(db))
	log.Print("starting server on :8080")
	err := http.ListenAndServe(":8080", handler)
	log.Fatal(err)
}

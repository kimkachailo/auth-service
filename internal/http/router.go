package http

import (
	"net/http"

	"github.com/kimkachailo/auth-service/internal/service"
)

type userStore interface {
	service.UserAdder
}

func NewRouter(db userStore) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", welcomePage)
	mux.HandleFunc("GET /users/{userID}", getUserInfo)
	mux.HandleFunc("POST /signup", postSignUp(db))
	mux.HandleFunc("DELETE /users/{userID}", deleteUser)
	mux.HandleFunc("GET /health", health)
	return mux
}

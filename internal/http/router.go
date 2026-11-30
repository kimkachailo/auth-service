package http

import (
	"net/http"

	"github.com/kimkachailo/auth-service/internal/service"
)

type authStore interface {
	service.UserAdder
	service.LoginStore
}

func NewRouter(db authStore) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", getHealth)
	mux.HandleFunc("GET /{$}", getWelcomePage)
	mux.HandleFunc("POST /signup", postSignUp(db))
	mux.HandleFunc("POST /login", postLogin(db))
	/* TODO
	mux.HandleFunc("GET /users/{userID}", getUserInfo)
	mux.HandleFunc("DELETE /users/{userID}", deleteUser)
	*/
	return mux
}

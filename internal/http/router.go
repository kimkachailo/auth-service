package http

import (
	"net/http"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/service"
)

type authStore interface {
	service.UserAdder
	SessionFinder
	FindUserByID(ID int) (domain.User, error)
	DeleteSession(tokenHash [32]byte)
}

func NewRouter(db authStore, loginService *service.LoginService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", getHealth)
	mux.HandleFunc("GET /{$}", getWelcomePage)
	mux.HandleFunc("POST /signup", postSignUp(db))
	mux.HandleFunc("POST /login", postLogin(loginService))
	mux.Handle("GET /me", ExtractToken(db, getMe(db)))
	mux.Handle("POST /logout", ExtractToken(db, postLogOut(db)))
	return mux
}

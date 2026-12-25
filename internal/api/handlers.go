package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	pw "github.com/kimkachailo/auth-service/internal/password"
)

type AuthService interface {
	SignUp(ctx context.Context, emailAddress, pass string) (domain.User, error)
	Login(ctx context.Context, emailAddress, password string) (string, time.Time, error)
	Logout(ctx context.Context, tokenHash [32]byte) error
	FindUserByID(ctx context.Context, ID int) (domain.User, error)
	FindSession(ctx context.Context, token string) (domain.Session, error)
}

type Handler interface {
	Routes() http.Handler
}

type handler struct {
	authService AuthService
}

func NewHandler(
	authService AuthService,
) Handler {
	return &handler{
		authService: authService,
	}
}

func (h *handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.getHealth)
	mux.HandleFunc("GET /{$}", h.getWelcomePage)
	mux.HandleFunc("POST /signup", h.postSignUp)
	mux.HandleFunc("POST /login", h.postLogin)
	mux.Handle("GET /users/me", ExtractToken(h.authService, http.HandlerFunc(h.getMe)))
	mux.Handle("POST /logout", ExtractToken(h.authService, http.HandlerFunc(h.postLogOut)))
	return mux
}

func (h *handler) getHealth(w http.ResponseWriter, _ *http.Request) {
	response := struct {
		Status string `json:"status"`
	}{
		Status: "ok",
	}
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("write response failed", "route", "/health", "err", err)
	}
}

func (h *handler) getWelcomePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Welcome to auth-service"))
}

func (h *handler) postSignUp(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	user, err := h.authService.SignUp(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, email.ErrInvalidEmail) {
			http.Error(w, email.ErrInvalidEmail.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, pw.ErrInvalidPassword) {
			http.Error(w, pw.ErrInvalidPassword.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			http.Error(w, domain.ErrEmailAlreadyExists.Error(), http.StatusConflict)
			return
		}
		slog.Error("signup failed", "route", "/signup", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var output struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
	}
	output.ID = user.ID
	output.Email = user.Email
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(output); err != nil {
		slog.Error("write response failed", "route", "/signup", "err", err)
	}

}

func (h *handler) postLogin(w http.ResponseWriter, r *http.Request) {
	input, ok := readCredentials(w, r)
	if !ok {
		return
	}
	token, expiresAt, err := h.authService.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		if errors.Is(err, domain.ErrWrongEmailOrPass) {
			http.Error(w, domain.ErrWrongEmailOrPass.Error(), http.StatusUnauthorized)
			return
		}
		slog.Error("login failed", "route", "/login", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var output struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expiresAt"`
	}
	output.Token = token
	output.ExpiresAt = expiresAt
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(output); err != nil {
		slog.Error("write response failed", "route", "/login", "err", err)
	}
}

func (h *handler) getMe(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value(sessionKey{}).(domain.Session)
	if !ok {
		slog.Error("missing session from context", "route", "/users/me")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	user, err := h.authService.FindUserByID(r.Context(), session.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		slog.Error("get profile failed", "route", "/users/me", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return

	}

	var output struct {
		ID        int       `json:"id"`
		Email     string    `json:"email"`
		CreatedAt time.Time `json:"createdAt"`
	}
	output.ID = user.ID
	output.Email = user.Email
	output.CreatedAt = user.CreatedAt
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(output); err != nil {
		slog.Error("write response failed", "route", "/users/me", "err", err)
	}
}

func (h *handler) postLogOut(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value(sessionKey{}).(domain.Session)
	if !ok {
		slog.Error("missing session from context", "route", "/logout")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if err := h.authService.Logout(r.Context(), session.TokenHash); err != nil {
		slog.Error("logout failed", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

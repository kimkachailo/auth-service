package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	"github.com/kimkachailo/auth-service/internal/hash"
	"github.com/kimkachailo/auth-service/internal/service"
)

func getHealth(w http.ResponseWriter, r *http.Request) {
	response := struct {
		Status string `json:"status"`
	}{
		Status: "ok",
	}
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write health response: %v", err)
	}
}

func getWelcomePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Welcome to auth-service"))
}

func postSignUp(db service.UserAdder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		input, ok := readCredentials(w, r)
		if !ok {
			return
		}
		user, err := service.SignUp(input.Email, input.Password, db)
		if err != nil {
			if errors.Is(err, email.ErrInvalidEmail) {
				http.Error(w, email.ErrInvalidEmail.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, hash.ErrInvalidPassword) {
				http.Error(w, hash.ErrInvalidPassword.Error(), http.StatusBadRequest)
				return
			}
			if errors.Is(err, domain.ErrEmailAlreadyExists) {
				http.Error(w, domain.ErrEmailAlreadyExists.Error(), http.StatusConflict)
				return
			}
			log.Printf("signup failed: %v", err)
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
			log.Printf("write signup response: %v", err)
		}

	}
}

func postLogin(db service.LoginStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		input, ok := readCredentials(w, r)
		if !ok {
			return
		}
		token, expiresAt, err := service.Login(input.Email, input.Password, db)
		if err != nil {
			if errors.Is(err, service.ErrWrongEmailOrPass) {
				http.Error(w, service.ErrWrongEmailOrPass.Error(), http.StatusUnauthorized)
				return
			}
			log.Printf("login failed: %v", err)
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
			log.Printf("write login response: %v", err)
		}
	}

}

func getMe(db authStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := r.Context().Value(sessionKey{}).(domain.Session)
		if !ok {
			log.Print("getMe: missing session in context")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		user, err := db.FindUserByID(session.UserID)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return

		}

		var output struct {
			ID        int    `json:"id"`
			Email     string `json:"email"`
			CreatedAt string `json:"createdAt"`
		}
		output.ID = user.ID
		output.Email = user.Email
		output.CreatedAt = user.CreatedAt
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(output); err != nil {
			log.Printf("write /me response: %v", err)
		}
	}
}

func postLogOut(db authStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := r.Context().Value(sessionKey{}).(domain.Session)
		if !ok {
			log.Print("postLogOut: missing session in context")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		db.DeleteSession(session.TokenHash)
		w.WriteHeader(http.StatusNoContent)
	}
}

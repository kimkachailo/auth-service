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
		userID, ok := r.Context().Value(userIDkey{}).(int)
		if !ok {
			log.Print("getMe: missing user ID in context")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		user, err := db.FindUserByID(userID)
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
			log.Printf("write // me response: %v", err)
		}
	}
}

/* TODO
func getUserInfo(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("userID"))
	if err != nil || userID < 1 {
		http.NotFound(w, r)
		return
	}

	var output struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		CreatedAt string `json:"created"`
	}
	output.ID = userID
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(output); err != nil {
		log.Printf("write echo response: %v", err)
	}
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("userID"))
	if err != nil || userID < 0 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "User with ID: %d was deleted", userID)
}
*/

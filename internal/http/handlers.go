package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	"github.com/kimkachailo/auth-service/internal/hash"
	"github.com/kimkachailo/auth-service/internal/service"
)

func health(w http.ResponseWriter, r *http.Request) {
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

func welcomePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Welcome to auth-service"))
}

func getUserInfo(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("userID"))
	if err != nil || userID < 0 {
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

	fmt.Fprintf(w, "Information about user with ID: %d", userID)
}

func postSignUp(db service.UserAdder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
		mediaT, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaT != "application/json" {
			http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
			return
		}

		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&input); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			http.Error(w, "expected one JSON value", http.StatusBadRequest)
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

func deleteUser(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("userID"))
	if err != nil || userID < 0 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "User with ID: %d was deleted", userID)
}

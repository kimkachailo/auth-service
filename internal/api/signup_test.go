package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kimkachailo/auth-service/internal/api"
	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/repository"
	"github.com/kimkachailo/auth-service/internal/service"
)

type failingDB struct {
	*repository.UserMemory
}

func (failingDB) AddUser(_ context.Context, _ string, _ string) (domain.User, error) {
	return domain.User{}, errors.New("storage unavailable")
}

func muxInit(t *testing.T) http.Handler {
	t.Helper()
	userRepo := repository.NewUserRepo()
	sessionRepo := repository.NewSessionRepo(1 * time.Hour)
	authService := service.NewAuthService(userRepo, sessionRepo)
	handler := api.NewHandler(authService)
	mux := handler.Routes()
	return mux
}

func TestSignUp(t *testing.T) {
	t.Run("failedDB", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"test@example.com","password":"Testpass123!"}`))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		authService := service.NewAuthService(failingDB{}, &repository.SessionMemory{})
		handler := api.NewHandler(authService)
		mux := handler.Routes()
		mux.ServeHTTP(rr, req)

		res := rr.Result()
		defer res.Body.Close()
		if res.StatusCode != http.StatusInternalServerError {
			t.Errorf("status: got %d; want %d", res.StatusCode, http.StatusInternalServerError)
			return
		}
	})

	t.Run("normalDB", func(t *testing.T) {
		mux := muxInit(t)
		req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"test@example.com","password":"Testpass123!"}`))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("status: got %d; want %d", rr.Code, http.StatusCreated)
			return
		}
		var body struct {
			ID    int    `json:"id"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body.ID != 1 || body.Email != "test@example.com" {
			t.Errorf("response: got id=%d email=%q, want id=1 email=%q",
				body.ID, body.Email, "test@example.com")
		}

		req = httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"test@example.com","password":"Testpass123!"}`))
		req.Header.Set("Content-Type", "application/json")

		rr = httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusConflict {
			t.Errorf("status: got %d; want %d", rr.Code, http.StatusConflict)
			return
		}
	})

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "invalidEmail",
			body:       `{"email":"example.com", "password":"Qwerty123!"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalidPassword",
			body:       `{"email":"test@example.com", "password":"qwerty123"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := muxInit(t)
			req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(tt.body))
			rr := httptest.NewRecorder()
			req.Header.Set("Content-Type", "application/json")

			mux.ServeHTTP(rr, req)
			if rr.Code != tt.wantStatus {
				t.Errorf("status: got %d; want %d", rr.Code, tt.wantStatus)
				return
			}
		})
	}
}

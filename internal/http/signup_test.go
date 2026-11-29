package http_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kimkachailo/auth-service/internal/domain"
	myhttp "github.com/kimkachailo/auth-service/internal/http"
	"github.com/kimkachailo/auth-service/internal/storage"
)

type failingDB struct{}

func (failingDB) AddUser(_, _, _ string) (domain.User, error) {
	return domain.User{}, errors.New("storage unavailable")
}
func TestSignUp(t *testing.T) {
	t.Run("failedDB", func(t *testing.T) {
		mux := myhttp.NewRouter(failingDB{})
		req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"test@example.com","password":"Testpass123!"}`))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		res := rr.Result()
		defer res.Body.Close()
		if res.StatusCode != http.StatusInternalServerError {
			t.Errorf("status: got %d; want %d", res.StatusCode, http.StatusInternalServerError)
			return
		}
	})

	t.Run("normalDB", func(t *testing.T) {
		mux := myhttp.NewRouter(storage.NewDatabase())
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

		req = httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"test@example.com","password":"Testpass123!"}`))
		rr = httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		if rr.Code != http.StatusUnsupportedMediaType {
			t.Errorf("status: got %d; want %d", rr.Code, http.StatusUnsupportedMediaType)
			return
		}
	})

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "tooLarge",
			body:       `{"email":"test@example.com", "password":"` + strings.Repeat("A", 8*1024) + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:       "extraJSON",
			body:       `{"email":"test@example.com", "password":"Qwerty123!"}{"email":"test@example.com", "password":"Qwerty123!"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "brokenJSON",
			body:       `{"email":test@example.c`,
			wantStatus: http.StatusBadRequest,
		},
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
			mux := myhttp.NewRouter(storage.NewDatabase())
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

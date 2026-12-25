package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kimkachailo/auth-service/internal/api"
	"github.com/kimkachailo/auth-service/internal/repository"
	"github.com/kimkachailo/auth-service/internal/service"
)

func login(t *testing.T, mux http.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"test@example.com", "password":"Test12345!"}`))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /login: got %d; want %d", rr.Code, http.StatusOK)
	}
	var session struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expiresAt"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&session); err != nil {
		t.Fatalf("decode /login: %v", err)
	}
	if session.Token == "" {
		t.Fatal("token is empty")
	}
	return session.Token
}

func checkProfile(t *testing.T, mux http.Handler, token string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/users/me", strings.NewReader(""))
	rr := httptest.NewRecorder()
	req.Header.Set("Authorization", "Bearer "+token)
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status: got %d; want %d", rr.Code, http.StatusOK)
		return
	}
	var user struct {
		ID        int    `json:"id"`
		Email     string `json:"email"`
		CreatedAt string `json:"createdAt"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&user); err != nil {
		t.Fatalf("decode /users/me: %v", err)
	}
	if user.Email != "test@example.com" {
		t.Errorf("user email: got %s; want test@example.com", user.Email)
	}
}

func TestSessionLifecycle(t *testing.T) {
	userRepo := repository.NewUserRepo()
	sessionRepo := repository.NewSessionRepo(1 * time.Hour)
	authService := service.NewAuthService(userRepo, sessionRepo)
	handler := api.NewHandler(authService)
	mux := handler.Routes()
	_, err := authService.SignUp(t.Context(), "test@example.com", "Test12345!")
	if err != nil {
		t.Fatal("signup failed")
	}

	tokenA := login(t, mux)
	tokenB := login(t, mux)
	if tokenA == tokenB {
		t.Error("tokens are equal")
		return
	}
	checkProfile(t, mux, tokenA)
	checkProfile(t, mux, tokenB)
	req := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(""))
	rr := httptest.NewRecorder()
	req.Header.Set("Authorization", "Bearer "+tokenA)
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Errorf("status: got %d; want %d", rr.Code, http.StatusNoContent)
		return
	}
	if rr.Body.Len() != 0 {
		t.Errorf("POST /logout: got %d body bytes; want 0", rr.Body.Len())
	}
	req = httptest.NewRequest(http.MethodGet, "/users/me", strings.NewReader(""))
	rr = httptest.NewRecorder()
	req.Header.Set("Authorization", "Bearer "+tokenA)
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d; want %d", rr.Code, http.StatusUnauthorized)
		return
	}
	checkProfile(t, mux, tokenB)

}

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kimkachailo/auth-service/internal/domain"
)

type SessionFinder interface {
	FindSession(ctx context.Context, token string) (domain.Session, error)
}

type sessionKey struct{}

func ExtractToken(sf SessionFinder, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			http.Error(w, domain.ErrSessionNotFound.Error(), http.StatusUnauthorized)
			return
		}
		session, err := sf.FindSession(r.Context(), token)
		if err != nil {
			if errors.Is(err, domain.ErrSessionNotFound) {
				http.Error(w, domain.ErrSessionNotFound.Error(), http.StatusUnauthorized)
				return
			}
			if errors.Is(err, domain.ErrSessionExpired) {
				http.Error(w, domain.ErrSessionExpired.Error(), http.StatusUnauthorized)
				return
			}
			slog.Error("find session", "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), sessionKey{}, session)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

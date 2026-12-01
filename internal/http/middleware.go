package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
)

type SessionFinder interface {
	FindSession(token string) (domain.Session, error)
}

type userIDkey struct{}

func ExtractToken(db SessionFinder, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || token == "" {
			http.Error(w, domain.ErrSessionNotFound.Error(), http.StatusUnauthorized)
			return
		}
		session, err := db.FindSession(token)
		if err != nil {
			http.Error(w, domain.ErrSessionNotFound.Error(), http.StatusUnauthorized)
			return
		}
		if !time.Now().Before(session.ExpiresAt) {
			http.Error(w, domain.ErrSessionNotFound.Error(), http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDkey{}, session.UserID)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

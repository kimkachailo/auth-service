package repository

import (
	"crypto/sha256"
	"log/slog"
	"sync"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
)

type SessionMemory struct {
	sessions map[[32]byte]domain.Session
	ttl      time.Duration
	mu       sync.RWMutex
}

func (s *SessionMemory) AddSession(userID int, tokenHash [32]byte) domain.Session {
	createdAt := time.Now()
	expiresAt := createdAt.Add(s.ttl)
	session := domain.Session{
		TokenHash: tokenHash,
		UserID:    userID,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.TokenHash] = session
	return session
}

func (s *SessionMemory) FindSession(token string) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[sha256.Sum256([]byte(token))]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return session, nil
}

func (s *SessionMemory) DeleteSession(tokenHash [32]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
}

func NewSessionRepo(ttl time.Duration) *SessionMemory {
	slog.Info("Session repository created")
	return &SessionMemory{
		sessions: make(map[[32]byte]domain.Session),
		ttl:      ttl,
	}
}

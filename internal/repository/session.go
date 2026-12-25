package repository

import (
	"context"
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

func (s *SessionMemory) AddSession(_ context.Context, userID int, tokenHash [32]byte) (domain.Session, error) {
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
	return session, nil
}

func (s *SessionMemory) FindSession(_ context.Context, tokenHash [32]byte) (domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[tokenHash]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return session, nil
}

func (s *SessionMemory) DeleteSession(_ context.Context, tokenHash [32]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
	return nil
}

func NewSessionRepo(ttl time.Duration) *SessionMemory {
	slog.Info("Session repository created")
	return &SessionMemory{
		sessions: make(map[[32]byte]domain.Session),
		ttl:      ttl,
	}
}

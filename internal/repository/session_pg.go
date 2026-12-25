package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kimkachailo/auth-service/internal/domain"
)

type SessionDB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type SessionPostgresRepo struct {
	db  SessionDB
	ttl time.Duration
}

func NewSessionPostgresRepo(db SessionDB, ttl time.Duration) *SessionPostgresRepo {
	slog.Info("session repository created")
	return &SessionPostgresRepo{
		db:  db,
		ttl: ttl,
	}
}

func (s *SessionPostgresRepo) AddSession(ctx context.Context, userID int, tokenHash [32]byte) (domain.Session, error) {
	output := domain.Session{
		TokenHash: tokenHash,
		UserID:    userID,
	}
	query := "INSERT INTO sessions (token_hash, user_id, expires) VALUES ($1, $2, NOW() + $3::interval) RETURNING created, expires"
	if err := s.db.QueryRow(ctx, query, tokenHash[:], userID, s.ttl).Scan(
		&output.CreatedAt,
		&output.ExpiresAt,
	); err != nil {
		return domain.Session{}, fmt.Errorf("add session: %w", err)
	}
	return output, nil
}

func (s *SessionPostgresRepo) FindSession(ctx context.Context, tokenHash [32]byte) (domain.Session, error) {
	output := domain.Session{
		TokenHash: tokenHash,
	}
	query := "SELECT user_id, created, expires FROM sessions WHERE token_hash = $1"
	if err := s.db.QueryRow(ctx, query, tokenHash[:]).Scan(
		&output.UserID,
		&output.CreatedAt,
		&output.ExpiresAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Session{}, domain.ErrSessionNotFound
		}
		return domain.Session{}, fmt.Errorf("find session: %w", err)
	}
	return output, nil
}

func (s *SessionPostgresRepo) DeleteSession(ctx context.Context, tokenHash [32]byte) error {
	query := "DELETE FROM sessions WHERE token_hash = $1"
	_, err := s.db.Exec(ctx, query, tokenHash[:])
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

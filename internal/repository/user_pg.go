package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kimkachailo/auth-service/internal/domain"
)

type UserDB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type UserPostgresRepo struct {
	db UserDB
}

func NewUserPostgresRepo(db UserDB) *UserPostgresRepo {
	slog.Info("user repository created")
	return &UserPostgresRepo{db: db}
}

func (u *UserPostgresRepo) AddUser(ctx context.Context, emailAddress string, pHash string) (domain.User, error) {
	output := domain.User{
		Email:        emailAddress,
		PasswordHash: pHash,
	}
	query := "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, created"
	if err := u.db.QueryRow(ctx, query, emailAddress, pHash).Scan(
		&output.ID,
		&output.CreatedAt,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_unique" {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
		return domain.User{}, fmt.Errorf("add user: %w", err)
	}
	return output, nil
}

func (u *UserPostgresRepo) FindUserByEmail(ctx context.Context, emailAddress string) (domain.User, error) {
	var output domain.User
	query := "SELECT id, email, password_hash, created FROM users WHERE email = $1"
	if err := u.db.QueryRow(ctx, query, emailAddress).Scan(
		&output.ID,
		&output.Email,
		&output.PasswordHash,
		&output.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("find user by email: %w", err)

	}
	return output, nil
}

func (u *UserPostgresRepo) FindUserByID(ctx context.Context, ID int) (domain.User, error) {
	var output domain.User
	query := "SELECT id, email, password_hash, created FROM users WHERE id = $1"
	if err := u.db.QueryRow(ctx, query, ID).Scan(
		&output.ID,
		&output.Email,
		&output.PasswordHash,
		&output.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("find user by id: %w", err)

	}
	return output, nil
}

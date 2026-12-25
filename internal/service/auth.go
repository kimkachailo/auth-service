package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	"github.com/kimkachailo/auth-service/internal/password"
	"golang.org/x/crypto/bcrypt"
)

type AuthUserRepository interface {
	AddUser(ctx context.Context, emailAddress string, pHash string) (domain.User, error)
	FindUserByEmail(ctx context.Context, emailAddress string) (domain.User, error)
	FindUserByID(ctx context.Context, ID int) (domain.User, error)
}

type AuthSessionRepository interface {
	AddSession(ctx context.Context, userID int, tokenHash [32]byte) (domain.Session, error)
	FindSession(ctx context.Context, tokenHash [32]byte) (domain.Session, error)
	DeleteSession(ctx context.Context, tokenHash [32]byte) error
}

type AuthService struct {
	userRepo    AuthUserRepository
	sessionRepo AuthSessionRepository
}

func NewAuthService(
	userRepo AuthUserRepository,
	sessionRepo AuthSessionRepository,
) *AuthService {
	slog.Info("Auth service initialized")
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
	}
}

func (a *AuthService) SignUp(ctx context.Context, emailAddress string, pass string) (domain.User, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		return domain.User{}, err
	}
	pHash, err := password.Hash(pass)
	if err != nil {
		return domain.User{}, err
	}
	user, err := a.userRepo.AddUser(ctx, validatedAddress, pHash)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (a *AuthService) Login(ctx context.Context, emailAddress string, password string) (string, time.Time, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		return "", time.Time{}, domain.ErrWrongEmailOrPass
	}
	user, err := a.userRepo.FindUserByEmail(ctx, validatedAddress)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", time.Time{}, domain.ErrWrongEmailOrPass
		}
		return "", time.Time{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", time.Time{}, domain.ErrWrongEmailOrPass
		}
		return "", time.Time{}, err
	}
	token := rand.Text()
	tokenHash := sha256.Sum256([]byte(token))
	session, err := a.sessionRepo.AddSession(ctx, user.ID, tokenHash)
	if err != nil {
		return "", time.Time{}, err
	}
	return token, session.ExpiresAt, nil
}

func (a *AuthService) Logout(ctx context.Context, tokenHash [32]byte) error {
	return a.sessionRepo.DeleteSession(ctx, tokenHash)
}

func (a *AuthService) FindSession(ctx context.Context, token string) (domain.Session, error) {
	tokenHash := sha256.Sum256([]byte(token))
	session, err := a.sessionRepo.FindSession(ctx, tokenHash)
	if err != nil {
		return domain.Session{}, err
	}
	if !time.Now().Before(session.ExpiresAt) {
		return domain.Session{}, domain.ErrSessionExpired
	}
	return session, nil
}

func (a *AuthService) FindUserByID(ctx context.Context, ID int) (domain.User, error) {
	return a.userRepo.FindUserByID(ctx, ID)
}

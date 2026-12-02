package service

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	"golang.org/x/crypto/bcrypt"
)

type LoginStore interface {
	FindUserByEmail(emailAddress string) (domain.User, error)
	AddSession(session domain.Session)
}

type LoginService struct {
	db  LoginStore
	ttl time.Duration
}

func NewLoginService(db LoginStore, ttl time.Duration) *LoginService {
	return &LoginService{
		db:  db,
		ttl: ttl,
	}
}

var ErrWrongEmailOrPass error = errors.New("wrong email or password")

func (l LoginService) Login(emailAddress string, password string) (string, time.Time, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		if errors.Is(err, email.ErrInvalidEmail) {
			return "", time.Time{}, ErrWrongEmailOrPass
		}
		return "", time.Time{}, err
	}
	user, err := l.db.FindUserByEmail(validatedAddress)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", time.Time{}, ErrWrongEmailOrPass
		}
		return "", time.Time{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", time.Time{}, ErrWrongEmailOrPass
		}
		return "", time.Time{}, err
	}

	token := rand.Text()
	createdAt := time.Now()
	expiresAt := createdAt.Add(l.ttl)
	tokenHash := sha256.Sum256([]byte(token))
	session := domain.Session{
		TokenHash: tokenHash,
		UserID:    user.ID,
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}

	l.db.AddSession(session)
	return token, expiresAt, nil
}

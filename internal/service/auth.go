package service

import (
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
	AddUser(emailAddress string, pHash string, timeStamp string) (domain.User, error)
	FindUserByEmail(emailAddress string) (domain.User, error)
	FindUserByID(ID int) (domain.User, error)
}

type AuthSessionRepository interface {
	AddSession(userID int, tokenHash [32]byte) domain.Session
	FindSession(token string) (domain.Session, error)
	DeleteSession(tokenHash [32]byte)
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

func (a *AuthService) SignUp(emailAddress string, pass string) (domain.User, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		return domain.User{}, err
	}
	pHash, err := password.Hash(pass)
	if err != nil {
		return domain.User{}, err
	}
	timeStamp := time.Now().UTC().Truncate(time.Second).String()
	user, err := a.userRepo.AddUser(validatedAddress, pHash, timeStamp)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (a *AuthService) Login(emailAddress string, password string) (string, time.Time, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		return "", time.Time{}, domain.ErrWrongEmailOrPass
	}
	user, err := a.userRepo.FindUserByEmail(validatedAddress)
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
	session := a.sessionRepo.AddSession(user.ID, tokenHash)
	return token, session.ExpiresAt, nil
}

func (a *AuthService) Logout(tokenHash [32]byte) {
	a.sessionRepo.DeleteSession(tokenHash)
}

func (a *AuthService) FindSession(token string) (domain.Session, error) {
	return a.sessionRepo.FindSession(token)
}

func (a *AuthService) FindUserByID(ID int) (domain.User, error) {
	return a.userRepo.FindUserByID(ID)
}

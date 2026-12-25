package repository

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
)

type UserMemory struct {
	users      map[int]domain.User
	lastUserID int
	mu         sync.RWMutex
}

func (u *UserMemory) AddUser(_ context.Context, emailAddress string, pHash string) (domain.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, v := range u.users {
		if v.Email == emailAddress {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
	}
	u.lastUserID++
	u.users[u.lastUserID] = domain.User{
		ID:           u.lastUserID,
		Email:        emailAddress,
		PasswordHash: pHash,
		CreatedAt:    time.Now().UTC().Truncate(time.Second),
	}
	return u.users[u.lastUserID], nil
}

func (u *UserMemory) FindUserByID(_ context.Context, ID int) (domain.User, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	v, ok := u.users[ID]
	if ok {
		return v, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (u *UserMemory) FindUserByEmail(_ context.Context, emailAddress string) (domain.User, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	for k, v := range u.users {
		if v.Email == emailAddress {
			return u.users[k], nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func NewUserRepo() *UserMemory {
	slog.Info("User repository created")
	return &UserMemory{
		users: make(map[int]domain.User),
	}
}

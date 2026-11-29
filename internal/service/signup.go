package service

import (
	"errors"
	"time"

	"github.com/kimkachailo/auth-service/internal/domain"
	"github.com/kimkachailo/auth-service/internal/email"
	"github.com/kimkachailo/auth-service/internal/hash"
)

type UserAdder interface {
	AddUser(emailAddress string, hash string, timeStamp string) (domain.User, error)
}

func SignUp(emailAddress string, password string, db UserAdder) (domain.User, error) {
	validatedAddress, err := email.Validate(emailAddress)
	if err != nil {
		if errors.Is(err, email.ErrInvalidEmail) {
			return domain.User{}, email.ErrInvalidEmail
		}
		return domain.User{}, err
	}
	pHash, err := hash.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	timeStamp := time.Now().UTC().Truncate(time.Second).String()
	user, err := db.AddUser(validatedAddress, pHash, timeStamp)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

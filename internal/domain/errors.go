package domain

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrSessionNotFound    = errors.New("session not found")
	ErrWrongEmailOrPass   = errors.New("wrong email or password")
	ErrSessionExpired     = errors.New("session expired")
)

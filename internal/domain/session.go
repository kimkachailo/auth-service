package domain

import "time"

type Session struct {
	TokenHash [32]byte
	UserID    int
	CreatedAt time.Time
	ExpiresAt time.Time
}

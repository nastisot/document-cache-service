package domain

import "time"

type Session struct {
	TokenHash [32]byte
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

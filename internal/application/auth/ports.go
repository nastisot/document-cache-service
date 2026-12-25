package auth

import (
	"context"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	FindByLogin(ctx context.Context, login string) (domain.User, error)
}

type SessionRepository interface {
	Create(ctx context.Context, session domain.Session) error
	FindActive(ctx context.Context, tokenHash [32]byte) (domain.Session, error)
	DeleteActive(ctx context.Context, tokenHash [32]byte) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) (bool, error)
}

type TokenProvider interface {
	Generate() (string, error)
	Hash(token string) [32]byte
}

type Clock interface {
	Now() time.Time
}

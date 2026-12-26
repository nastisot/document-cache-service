package auth

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type sessionRepositoryStub struct {
	createFn     func(context.Context, domain.Session) error
	findActiveFn func(context.Context, [32]byte) (domain.Session, error)
	deleteFn     func(context.Context, [32]byte) error
}

func (r *sessionRepositoryStub) Create(ctx context.Context, session domain.Session) error {
	return r.createFn(ctx, session)
}

func (r *sessionRepositoryStub) FindActive(ctx context.Context, tokenHash [32]byte) (domain.Session, error) {
	return r.findActiveFn(ctx, tokenHash)
}

func (r *sessionRepositoryStub) DeleteActive(ctx context.Context, tokenHash [32]byte) error {
	return r.deleteFn(ctx, tokenHash)
}

type tokenProviderStub struct {
	token string
}

func (p tokenProviderStub) Generate() (string, error) {
	return p.token, nil
}

func (p tokenProviderStub) Hash(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestLogin_Success(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

	const token = "test-session-token"
	const ttl = 24 * time.Hour

	users := &userRepositoryStub{
		findByLoginFn: func(ctx context.Context, login string) (domain.User, error) {
			if login != "testuser123" {
				t.Fatal("unexpected login")
			}

			return domain.User{
				ID:           42,
				Login:        login,
				PasswordHash: "stored-hash",
			}, nil
		},
	}

	hasher := &passwordHasherStub{
		verifyFn: func(password, hash string) (bool, error) {
			return password == "Strong123!" &&
				hash == "stored-hash", nil
		},
	}

	var savedSession domain.Session
	var createCalls int

	sessions := &sessionRepositoryStub{
		createFn: func(ctx context.Context, session domain.Session) error {
			createCalls++
			savedSession = session
			return nil
		},
	}

	service := NewService(users, sessions, hasher, tokenProviderStub{token: token}, fixedClock{now: now}, "admin-secret", ttl)

	result, err := service.Login(
		context.Background(),
		LoginInput{
			Login:    "testuser123",
			Password: "Strong123!",
		},
	)

	if err != nil {
		t.Fatalf("Login() failed: %v", err)
	}

	if result != token {
		t.Error("unexpected token")
	}

	if createCalls != 1 {
		t.Fatalf("Create() called %d times, want 1", createCalls)
	}

	if savedSession.UserID != 42 {
		t.Error("unexpected session user ID")
	}

	if savedSession.TokenHash != sha256.Sum256([]byte(token)) {
		t.Error("unexpected token hash")
	}

	if !savedSession.CreatedAt.Equal(now) {
		t.Error("unexpected creation time")
	}

	if !savedSession.ExpiresAt.Equal(now.Add(ttl)) {
		t.Error("unexpected expiration time")
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	tests := []struct {
		name    string
		findErr error
	}{
		{
			name:    "unknown user",
			findErr: domain.ErrUserNotFound,
		},
		{
			name: "wrong password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &userRepositoryStub{
				findByLoginFn: func(context.Context, string) (domain.User, error) {
					return domain.User{
						ID:           42,
						PasswordHash: "stored-hash",
					}, tt.findErr
				},
			}

			hasher := &passwordHasherStub{
				verifyFn: func(string, string) (bool, error) {
					return false, nil
				},
			}

			sessions := &sessionRepositoryStub{
				createFn: func(context.Context, domain.Session) error {
					t.Fatal("session must not be created")
					return nil
				},
			}

			service := NewService(users, sessions, hasher, tokenProviderStub{}, nil, "admin-secret", time.Hour)

			token, err := service.Login(
				context.Background(),
				LoginInput{
					Login:    "testuser123",
					Password: "wrong-password",
				},
			)

			if !errors.Is(err, domain.ErrUnauthorized) {
				t.Errorf("unexpected error: %v", err)
			}

			if token != "" {
				t.Error("token must not be issued")
			}
		})
	}
}

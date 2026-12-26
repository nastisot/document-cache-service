package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type userRepositoryStub struct {
	createFn      func(context.Context, domain.User) error
	findByLoginFn func(context.Context, string) (domain.User, error)
}

func (r *userRepositoryStub) Create(ctx context.Context, user domain.User) error {
	return r.createFn(ctx, user)
}

func (r *userRepositoryStub) FindByLogin(ctx context.Context, login string) (domain.User, error) {
	return r.findByLoginFn(ctx, login)
}

type passwordHasherStub struct {
	hashFn   func(string) (string, error)
	verifyFn func(string, string) (bool, error)
}

func (h *passwordHasherStub) Hash(password string) (string, error) {
	return h.hashFn(password)
}

func (h *passwordHasherStub) Verify(password, encodedHash string) (bool, error) {
	return h.verifyFn(password, encodedHash)
}

func TestRegister_Success(t *testing.T) {
	input := RegisterInput{
		AdminToken: "admin-secret",
		Login:      "testuser123",
		Password:   "Strong123!",
	}

	var savedUser domain.User
	var createCalls int

	repo := &userRepositoryStub{
		createFn: func(ctx context.Context, user domain.User) error {
			createCalls++
			savedUser = user
			return nil
		},
	}

	hasher := &passwordHasherStub{
		hashFn: func(password string) (string, error) {
			if password != input.Password {
				t.Fatal("unexpected password")
			}

			return "hashed-password", nil
		},
	}

	service := NewService(repo, nil, hasher, nil, nil, "admin-secret", 0)

	err := service.Register(context.Background(), input)
	if err != nil {
		t.Fatalf("Register() failed: %v", err)
	}

	if createCalls != 1 {
		t.Fatalf("Create() called %d times, want 1", createCalls)
	}

	if savedUser.Login != input.Login {
		t.Errorf("unexpected login: %s", savedUser.Login)
	}

	if savedUser.PasswordHash != "hashed-password" {
		t.Error("repository must receive the hashed password")
	}
}

func TestRegister_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input RegisterInput
		want  error
	}{
		{
			name: "invalid admin token",
			input: RegisterInput{
				AdminToken: "wrong-token",
				Login:      "testuser123",
				Password:   "Strong123!",
			},
			want: domain.ErrUnauthorized,
		},
		{
			name: "short login",
			input: RegisterInput{
				AdminToken: "admin-secret",
				Login:      "test",
				Password:   "Strong123!",
			},
			want: domain.ErrInvalidInput,
		},
		{
			name: "invalid login characters",
			input: RegisterInput{
				AdminToken: "admin-secret",
				Login:      "test_user123",
				Password:   "Strong123!",
			},
			want: domain.ErrInvalidInput,
		},
		{
			name: "short password",
			input: RegisterInput{
				AdminToken: "admin-secret",
				Login:      "testuser123",
				Password:   "Ab1!",
			},
			want: domain.ErrInvalidInput,
		},
		{
			name: "weak password",
			input: RegisterInput{
				AdminToken: "admin-secret",
				Login:      "testuser123",
				Password:   "password123",
			},
			want: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &userRepositoryStub{
				createFn: func(context.Context, domain.User) error {
					t.Fatal("repository must not be called")
					return nil
				},
			}

			hasher := &passwordHasherStub{
				hashFn: func(string) (string, error) {
					t.Fatal("hasher must not be called")
					return "", nil
				},
			}

			service := NewService(repo, nil, hasher, nil, nil, "admin-secret", 0)

			err := service.Register(context.Background(), tt.input)

			if !errors.Is(err, tt.want) {
				t.Errorf("Register() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRegister_RepositoryError(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "duplicate login",
			err:  domain.ErrUserAlreadyExists,
		},
		{
			name: "database unavailable",
			err:  errors.New("database unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &userRepositoryStub{
				createFn: func(context.Context, domain.User) error {
					return tt.err
				},
			}

			hasher := &passwordHasherStub{
				hashFn: func(string) (string, error) {
					return "hashed-password", nil
				},
			}

			service := NewService(repo, nil, hasher, nil, nil, "admin-secret", 0)

			err := service.Register(
				context.Background(),
				RegisterInput{
					AdminToken: "admin-secret",
					Login:      "testuser123",
					Password:   "Strong123!",
				},
			)

			if !errors.Is(err, tt.err) {
				t.Errorf("Register() = %v, want %v", err, tt.err)
			}
		})
	}
}

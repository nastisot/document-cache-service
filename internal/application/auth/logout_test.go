package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestLogout(t *testing.T) {
	tests := []struct {
		name  string
		token string
		dbErr error
		want  error
	}{
		{
			name:  "successful logout",
			token: "valid-token",
		},
		{
			name:  "session not found",
			token: "invalid-token",
			dbErr: domain.ErrSessionNotFound,
			want:  domain.ErrUnauthorized,
		},
		{
			name: "empty token",
			want: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := &sessionRepositoryStub{
				deleteFn: func(ctx context.Context, hash [32]byte) error {
					if tt.token == "" {
						t.Fatal("repository must not be called")
					}

					if hash != sha256.Sum256([]byte(tt.token)) {
						t.Fatal("unexpected token hash")
					}

					return tt.dbErr
				},
			}

			service := NewService(nil, sessions, nil, tokenProviderStub{}, nil, "", 0)

			err := service.Logout(context.Background(), tt.token)

			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}
}

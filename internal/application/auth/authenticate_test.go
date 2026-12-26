package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestAuthenticate(t *testing.T) {
	tests := []struct {
		name   string
		token  string
		dbErr  error
		wantID int64
		want   error
	}{
		{
			name:   "active session",
			token:  "valid-token",
			wantID: 42,
		},
		{
			name:  "missing or expired session",
			token: "invalid-token",
			dbErr: domain.ErrSessionNotFound,
			want:  domain.ErrUnauthorized,
		},
		{
			name: "empty token",
			want: domain.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := &sessionRepositoryStub{
				findActiveFn: func(ctx context.Context, hash [32]byte) (domain.Session, error) {
					if tt.token == "" {
						t.Fatal("repository must not be called")
					}

					if hash != sha256.Sum256([]byte(tt.token)) {
						t.Fatal("unexpected token hash")
					}

					return domain.Session{
						UserID: 42,
					}, tt.dbErr
				},
			}

			service := NewService(nil, sessions, nil, tokenProviderStub{}, nil, "", 0)

			userID, err := service.Authenticate(context.Background(), tt.token)

			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}

			if userID != tt.wantID {
				t.Errorf("user ID = %d, want %d", userID, tt.wantID)
			}
		})
	}
}

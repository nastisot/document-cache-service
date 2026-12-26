package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type authenticatorStub struct {
	authenticateFn func(context.Context, string) (int64, error)
}

func (s authenticatorStub) Authenticate(ctx context.Context, token string) (int64, error) {
	return s.authenticateFn(ctx, token)
}

func TestAuthMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		token      string
		authErr    error
		wantStatus int
		wantCall   bool
	}{
		{
			name:       "valid token",
			token:      "valid-token",
			wantStatus: http.StatusOK,
			wantCall:   true,
		},
		{
			name:       "invalid token",
			token:      "invalid-token",
			authErr:    domain.ErrUnauthorized,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing token",
			authErr:    domain.ErrUnauthorized,
			wantStatus: http.StatusUnauthorized,
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false

			authenticator := authenticatorStub{
				authenticateFn: func(ctx context.Context, token string) (int64, error) {
					if token != tt.token {
						t.Error("unexpected token")
					}

					return 42, tt.authErr
				},
			}

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true

				userID, ok := userIDFromContext(
					r.Context(),
				)

				if !ok || userID != 42 {
					t.Error("user ID missing from context")
				}

				w.WriteHeader(http.StatusOK)
			},
			)

			handler := AuthMiddleware(authenticator, logger)(next)

			req := httptest.NewRequest(http.MethodGet, "/api/docs?token="+tt.token, nil)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if called != tt.wantCall {
				t.Errorf("next called = %v, want %v", called, tt.wantCall)
			}
		})
	}
}

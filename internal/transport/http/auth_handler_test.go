package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nastisot/document-cache-service/internal/application/auth"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type authServiceStub struct {
	registerFn func(context.Context, auth.RegisterInput) error
}

func (s *authServiceStub) Register(ctx context.Context, input auth.RegisterInput) error {
	return s.registerFn(ctx, input)
}

func TestAuthHandler_Register(t *testing.T) {
	const validBody = `{
		"token": "admin-secret",
		"login": "testuser123",
		"pswd": "Strong123!"
	}`

	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
		wantCall   bool
	}{
		{
			name:       "successful registration",
			body:       validBody,
			wantStatus: http.StatusOK,
			wantCall:   true,
		},
		{
			name:       "malformed JSON",
			body:       `{"login":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "oversized body",
			body:       strings.Repeat("x", maxAuthBodySize+1),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unauthorized",
			body:       validBody,
			serviceErr: domain.ErrUnauthorized,
			wantStatus: http.StatusUnauthorized,
			wantCall:   true,
		},
		{
			name:       "duplicate login",
			body:       validBody,
			serviceErr: domain.ErrUserAlreadyExists,
			wantStatus: http.StatusBadRequest,
			wantCall:   true,
		},
		{
			name:       "internal error",
			body:       validBody,
			serviceErr: errors.New("database connection failed"),
			wantStatus: http.StatusInternalServerError,
			wantCall:   true,
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false

			service := &authServiceStub{
				registerFn: func(ctx context.Context, input auth.RegisterInput) error {
					called = true

					if input.Login != "testuser123" ||
						input.AdminToken != "admin-secret" ||
						input.Password != "Strong123!" {
						t.Error("unexpected registration input")
					}

					return tt.serviceErr
				},
			}

			handler := NewAuthHandler(service, logger)
			router := NewRouter(handler)

			req := httptest.NewRequest(http.MethodPost, "/api/register", strings.NewReader(tt.body))

			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if called != tt.wantCall {
				t.Errorf("service called = %v, want %v", called, tt.wantCall)
			}

			var body struct {
				Error    *apiError         `json:"error"`
				Response *registerResponse `json:"response"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}

			if tt.wantStatus == http.StatusOK {
				if body.Error != nil ||
					body.Response == nil || body.Response.Login != "testuser123" {
					t.Fatal("unexpected success response")
				}
			} else {
				if body.Error == nil || body.Error.Code != tt.wantStatus || body.Response != nil {
					t.Fatal("unexpected error response")
				}
			}

			if tt.wantStatus == http.StatusInternalServerError {
				if body.Error.Text != "internal server error" {
					t.Error("internal error details exposed")
				}
			}
		})
	}
}

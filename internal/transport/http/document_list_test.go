package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestDocumentHandler_List(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			authenticator := &authenticatorStub{
				authenticateFn: func(ctx context.Context, token string) (int64, error) {
					if token != "valid-token" {
						t.Error("unexpected token")
					}

					return 42, nil
				},
			}

			calls := 0

			service := &documentServiceStub{
				listFn: func(ctx context.Context, input document.ListInput) ([]document.DocumentSummary, error) {
					calls++

					if input.ViewerID != 42 || input.OwnerLogin != "alice123" || input.Key != "public" || input.Value != "true" || input.Limit != 20 {
						t.Errorf("unexpected input: %+v", input)
					}

					return []document.DocumentSummary{
						{
							ID:       "document-id",
							Name:     "contract.json",
							MIMEType: "application/json",
							IsPublic: true,
							CreatedAt: time.Date(
								2026, 12, 26,
								12, 30, 0, 0,
								time.UTC,
							),
						},
					}, nil
				},
			}

			handler := NewDocumentHandler(service, authenticator, slog.Default(), 1024, 1024)
			protected := AuthMiddleware(authenticator, slog.Default())

			mux := http.NewServeMux()

			mux.Handle("GET /api/docs", HeadMiddleware(protected(http.HandlerFunc(handler.List))))

			request := httptest.NewRequest(
				method,
				"/api/docs?token=valid-token"+
					"&login=alice123"+
					"&key=public&value=true&limit=20",
				nil,
			)

			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}

			if calls != 1 {
				t.Fatal("expected one service call")
			}

			if recorder.Header().Get("Content-Type") != "application/json" {
				t.Error("unexpected content type")
			}

			if method == http.MethodHead {
				if recorder.Body.Len() != 0 {
					t.Error("HEAD must not return a body")
				}

				return
			}

			var response struct {
				Data documentListResponse `json:"data"`
			}

			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}

			if len(response.Data.Docs) != 1 {
				t.Fatal("expected one document")
			}

			doc := response.Data.Docs[0]

			if doc.Name != "contract.json" || doc.Created != "2026-12-26 12:30:00" || !doc.Public {
				t.Error("unexpected document response")
			}

			if doc.Grant == nil {
				t.Error("grant must be an empty array")
			}
		})
	}
}

func TestDocumentHandler_ListInvalidQuery(t *testing.T) {
	tests := []string{
		"limit=0",
		"limit=-1",
		"limit=abc",
		"limit=",
		"limit=10&limit=20",
		"key=name",
		"value=contract.json",
		"key=&value=",
		"key=name&value=",
	}

	handler := NewDocumentHandler(nil, nil, slog.Default(), 1024, 1024)

	for _, query := range tests {
		t.Run(query, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/docs?"+query, nil)

			ctx := context.WithValue(request.Context(), userIDKey, int64(42))

			recorder := httptest.NewRecorder()

			handler.List(recorder, request.WithContext(ctx))

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", recorder.Code)
			}
		})
	}
}

func TestDocumentHandler_HeadErrors(t *testing.T) {
	tests := []struct {
		name       string
		authErr    error
		listErr    error
		wantStatus int
	}{
		{
			name:       "unauthorized",
			authErr:    domain.ErrUnauthorized,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "owner not found",
			listErr:    domain.ErrUserNotFound,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authenticator := &authenticatorStub{
				authenticateFn: func(ctx context.Context, token string) (int64, error) {
					return 42, tt.authErr
				},
			}

			service := &documentServiceStub{
				listFn: func(ctx context.Context, input document.ListInput) ([]document.DocumentSummary, error) {
					if tt.authErr != nil {
						t.Fatal("service must not be called")
					}

					return nil, tt.listErr
				},
			}

			handler := NewDocumentHandler(service, authenticator, slog.Default(), 1024, 1024)
			protected := AuthMiddleware(authenticator, slog.Default())
			endpoint := HeadMiddleware(protected(http.HandlerFunc(handler.List)))
			request := httptest.NewRequest(http.MethodHead, "/api/docs?token=test-token", nil)
			recorder := httptest.NewRecorder()

			endpoint.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}

			if recorder.Body.Len() != 0 {
				t.Error("HEAD error must not contain a body")
			}
		})
	}
}

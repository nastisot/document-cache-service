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

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestDocumentHandler_GetJSON(t *testing.T) {
	id := uuid.NewString()

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			service := &documentServiceStub{
				getFn: func(ctx context.Context, input document.GetInput) (document.GetResult, error) {
					if input.ViewerID != 42 || input.DocumentID != id {
						t.Error("unexpected input")
					}

					if input.MetadataOnly != (method == http.MethodHead) {
						t.Error("unexpected MetadataOnly")
					}

					return document.GetResult{
						MIMEType: "application/json",
						JSONData: []byte(`{"amount":15000}`),
					}, nil
				},
			}

			handler := NewDocumentHandler(service, nil, slog.Default(), 1024, 1024)
			request := httptest.NewRequest(method, "/api/docs/"+id, nil)
			request.SetPathValue("id", id)
			ctx := context.WithValue(request.Context(), userIDKey, int64(42))
			recorder := httptest.NewRecorder()

			HeadMiddleware(http.HandlerFunc(handler.Get)).ServeHTTP(recorder, request.WithContext(ctx))

			if recorder.Code != http.StatusOK {
				t.Fatalf("unexpected status: %d", recorder.Code)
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
				Data struct {
					Amount int `json:"amount"`
				} `json:"data"`
			}

			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}

			if response.Data.Amount != 15000 {
				t.Error("unexpected JSON content")
			}
		})
	}
}

type trackedFile struct {
	io.Reader
	closed bool
}

func (f *trackedFile) Close() error {
	f.closed = true
	return nil
}

func TestDocumentHandler_GetFile(t *testing.T) {
	const content = "hello world"

	file := &trackedFile{
		Reader: strings.NewReader(content),
	}

	service := &documentServiceStub{
		getFn: func(ctx context.Context, input document.GetInput) (document.GetResult, error) {
			return document.GetResult{
				Name:     "document.txt",
				MIMEType: "text/plain",
				HasFile:  true,
				FileSize: int64(len(content)),
				File:     file,
			}, nil
		},
	}

	handler := NewDocumentHandler(service, nil, slog.Default(), 1024, 1024)
	id := uuid.NewString()
	request := httptest.NewRequest(http.MethodGet, "/api/docs/"+id, nil)
	request.SetPathValue("id", id)
	ctx := context.WithValue(request.Context(), userIDKey, int64(42))
	recorder := httptest.NewRecorder()

	handler.Get(recorder, request.WithContext(ctx))

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}

	if recorder.Body.String() != content {
		t.Error("unexpected file content")
	}

	if recorder.Header().Get("Content-Type") != "text/plain" {
		t.Error("unexpected content type")
	}

	if recorder.Header().Get("Content-Length") != "11" {
		t.Error("unexpected content length")
	}

	if recorder.Header().Get("Content-Disposition") !=
		"attachment; filename=document.txt" {
		t.Error("unexpected content disposition")
	}

	if !file.closed {
		t.Error("file must be closed")
	}
}

func TestDocumentHandler_HeadFile(t *testing.T) {
	service := &documentServiceStub{
		getFn: func(ctx context.Context, input document.GetInput) (document.GetResult, error) {
			if !input.MetadataOnly {
				t.Error("expected metadata-only request")
			}

			return document.GetResult{
				Name:     "document.txt",
				MIMEType: "text/plain",
				HasFile:  true,
				FileSize: 11,
			}, nil
		},
	}

	handler := NewDocumentHandler(service, nil, slog.Default(), 1024, 1024)
	id := uuid.NewString()
	request := httptest.NewRequest(http.MethodHead, "/api/docs/"+id, nil)
	request.SetPathValue("id", id)
	ctx := context.WithValue(request.Context(), userIDKey, int64(42))
	recorder := httptest.NewRecorder()

	HeadMiddleware(http.HandlerFunc(handler.Get)).ServeHTTP(recorder, request.WithContext(ctx))

	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}

	if recorder.Body.Len() != 0 {
		t.Error("HEAD must not return a body")
	}

	if recorder.Header().Get("Content-Length") != "11" {
		t.Error("unexpected content length")
	}

	if recorder.Header().Get("Content-Type") != "text/plain" {
		t.Error("unexpected content type")
	}
}

func TestDocumentHandler_GetErrors(t *testing.T) {
	tests := []struct {
		name       string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "invalid ID",
			serviceErr: domain.ErrInvalidInput,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "not found",
			serviceErr: domain.ErrDocumentNotFound,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "forbidden",
			serviceErr: domain.ErrForbidden,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "unauthorized",
			serviceErr: domain.ErrUnauthorized,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "internal error",
			serviceErr: errors.New("storage failure"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(tt.name+"/"+method, func(t *testing.T) {
				service := &documentServiceStub{
					getFn: func(ctx context.Context, input document.GetInput) (document.GetResult, error) {
						return document.GetResult{}, tt.serviceErr
					},
				}

				handler := NewDocumentHandler(service, nil, slog.Default(), 1024, 1024)
				request := httptest.NewRequest(method, "/api/docs/test-id", nil)
				request.SetPathValue("id", "test-id")
				ctx := context.WithValue(request.Context(), userIDKey, int64(42))
				recorder := httptest.NewRecorder()

				HeadMiddleware(http.HandlerFunc(handler.Get)).ServeHTTP(recorder, request.WithContext(ctx))

				if recorder.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
				}

				if method == http.MethodHead {
					if recorder.Body.Len() != 0 {
						t.Error("HEAD contains a body")
					}

					return
				}

				if strings.Contains(recorder.Body.String(), "storage failure") {
					t.Error("internal error details exposed")
				}
			})
		}
	}
}

type interruptedReader struct {
	sent bool
}

func (r *interruptedReader) Read(p []byte) (int, error) {
	if !r.sent {
		r.sent = true
		return copy(p, "partial"), nil
	}

	return 0, errors.New("read interrupted")
}

func TestDocumentHandler_InterruptedTransfer(t *testing.T) {
	file := &trackedFile{
		Reader: &interruptedReader{},
	}

	service := &documentServiceStub{
		getFn: func(ctx context.Context, input document.GetInput) (document.GetResult, error) {
			return document.GetResult{
				Name:     "document.txt",
				MIMEType: "text/plain",
				HasFile:  true,
				FileSize: 100,
				File:     file,
			}, nil
		},
	}

	handler := NewDocumentHandler(service, nil, slog.Default(), 1024, 1024)
	request := httptest.NewRequest(http.MethodGet, "/api/docs/test-id", nil)
	request.SetPathValue("id", "test-id")
	ctx := context.WithValue(request.Context(), userIDKey, int64(42))
	recorder := httptest.NewRecorder()

	handler.Get(recorder, request.WithContext(ctx))

	if recorder.Code != http.StatusOK {
		t.Error("response status was unexpectedly changed")
	}

	if recorder.Body.String() != "partial" {
		t.Error("file response was corrupted")
	}

	if !file.closed {
		t.Error("file must be closed after transfer failure")
	}
}

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type documentServiceStub struct {
	uploadFn func(context.Context, document.UploadInput) (domain.Document, error)
	listFn   func(context.Context, document.ListInput) ([]document.DocumentSummary, error)
	getFn    func(context.Context, document.GetInput) (document.GetResult, error)
	deleteFn func(context.Context, document.DeleteInput) error
}

func (s *documentServiceStub) Upload(ctx context.Context, input document.UploadInput) (domain.Document, error) {
	return s.uploadFn(ctx, input)
}

func (s *documentServiceStub) List(ctx context.Context, input document.ListInput) ([]document.DocumentSummary, error) {
	return s.listFn(ctx, input)
}

func (s *documentServiceStub) Get(ctx context.Context, input document.GetInput) (document.GetResult, error) {
	return s.getFn(ctx, input)
}

func (s *documentServiceStub) Delete(ctx context.Context, input document.DeleteInput) error {
	return s.deleteFn(ctx, input)
}

type multipartField struct {
	name  string
	value string
}

func newUploadRequest(t *testing.T, fields ...multipartField) *http.Request {
	t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	for _, field := range fields {
		var err error

		if field.name == "file" {
			var part io.Writer

			part, err = writer.CreateFormFile(field.name, "document.txt")
			if err == nil {
				_, err = io.WriteString(part, field.value)
			}
		} else {
			err = writer.WriteField(field.name, field.value)
		}

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/docs", &body)

	request.Header.Set("Content-Type", writer.FormDataContentType())

	return request
}

func TestDocumentHandler_UploadFile(t *testing.T) {
	var temporaryPath string

	authenticator := &authenticatorStub{
		authenticateFn: func(ctx context.Context, token string) (int64, error) {
			if token != "valid-token" {
				t.Error("unexpected token")
			}
			return 42, nil
		},
	}

	service := &documentServiceStub{
		uploadFn: func(ctx context.Context, input document.UploadInput) (domain.Document, error) {
			if input.OwnerID != 42 {
				t.Error("unexpected owner ID")
			}

			if input.Name != "document.txt" || !input.HasFile {
				t.Error("unexpected metadata")
			}

			if string(input.JSONData) != `{"version":1}` {
				t.Error("unexpected JSON content")
			}

			file, ok := input.File.(*os.File)
			if !ok {
				t.Fatal("expected temporary file")
			}

			temporaryPath = file.Name()

			data, err := io.ReadAll(input.File)
			if err != nil {
				t.Fatal(err)
			}

			if string(data) != "hello world" {
				t.Error("unexpected file content")
			}

			key := "storage-key"

			return domain.Document{
				Name:       input.Name,
				JSONData:   input.JSONData,
				StorageKey: &key,
			}, nil
		},
	}

	handler := NewDocumentHandler(service, authenticator, slog.Default(), 1024, 1024)

	request := newUploadRequest(
		t,
		multipartField{"file", "hello world"},
		multipartField{"json", `{"version":1}`},
		multipartField{
			"meta",
			`{
				"name":"document.txt",
				"file":true,
				"token":"valid-token",
				"mime":"text/plain"
			}`,
		},
	)

	recorder := httptest.NewRecorder()

	handler.Upload(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response struct {
		Data uploadResponse `json:"data"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Data.File != "document.txt" {
		t.Error("unexpected response filename")
	}

	if string(response.Data.JSON) != `{"version":1}` {
		t.Error("unexpected response JSON")
	}

	if temporaryPath == "" {
		t.Fatal("temporary file was not created")
	}

	if _, err := os.Stat(temporaryPath); !os.IsNotExist(err) {
		t.Fatal("temporary file must be removed")
	}
}

func TestDocumentHandler_UploadJSONOnly(t *testing.T) {
	authenticator := &authenticatorStub{
		authenticateFn: func(ctx context.Context, token string) (int64, error) {
			return 42, nil
		},
	}

	service := &documentServiceStub{
		uploadFn: func(ctx context.Context, input document.UploadInput) (domain.Document, error) {
			if input.File != nil || input.HasFile {
				t.Fatal("JSON-only upload must not contain a file")
			}

			return domain.Document{
				Name:     input.Name,
				JSONData: input.JSONData,
			}, nil
		},
	}

	handler := NewDocumentHandler(service, authenticator, slog.Default(), 1024, 1024)

	request := newUploadRequest(
		t,
		multipartField{
			"meta",
			`{
				"name":"contract.json",
				"file":false,
				"token":"valid-token"
			}`,
		},
		multipartField{"json", `{"amount":15000}`},
	)

	recorder := httptest.NewRecorder()

	handler.Upload(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response struct {
		Data map[string]json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if _, exists := response.Data["file"]; exists {
		t.Error("file field must be omitted")
	}

	if string(response.Data["json"]) != `{"amount":15000}` {
		t.Error("unexpected JSON response")
	}
}

func TestDocumentHandler_InvalidUpload(t *testing.T) {
	const validMeta = `{
		"name":"document.txt",
		"file":true,
		"token":"valid-token",
		"mime":"text/plain"
	}`

	tests := []struct {
		name   string
		fields []multipartField
	}{
		{
			name: "missing metadata",
			fields: []multipartField{
				{"file", "content"},
			},
		},
		{
			name: "invalid metadata",
			fields: []multipartField{
				{"meta", `{"name":}`},
			},
		},
		{
			name: "duplicate metadata",
			fields: []multipartField{
				{"meta", validMeta},
				{"meta", validMeta},
			},
		},
		{
			name: "file too large",
			fields: []multipartField{
				{"meta", validMeta},
				{"file", strings.Repeat("x", 1025)},
			},
		},
		{
			name: "JSON too large",
			fields: []multipartField{
				{"meta", validMeta},
				{"json", strings.Repeat("x", 1025)},
			},
		},
		{
			name: "invalid JSON",
			fields: []multipartField{
				{"meta", validMeta},
				{"json", `{"value":}`},
			},
		},
		{
			name: "unexpected field",
			fields: []multipartField{
				{"meta", validMeta},
				{"unknown", "content"},
			},
		},
	}

	handler := NewDocumentHandler(nil, nil, slog.Default(), 1024, 1024)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := newUploadRequest(t, tt.fields...)
			recorder := httptest.NewRecorder()

			handler.Upload(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestDocumentHandler_Unauthorized(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{
			name:  "invalid token",
			token: "invalid-token",
		},
		{
			name: "missing token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authenticator := &authenticatorStub{
				authenticateFn: func(ctx context.Context, token string) (int64, error) {
					if token != tt.token {
						t.Error("unexpected token")
					}

					return 0, domain.ErrUnauthorized
				},
			}

			handler := NewDocumentHandler(nil, authenticator, slog.Default(), 1024, 1024)

			meta, err := json.Marshal(uploadMeta{
				Name:     "document.txt",
				File:     true,
				Token:    tt.token,
				MIMEType: "text/plain",
			})
			if err != nil {
				t.Fatal(err)
			}

			request := newUploadRequest(t, multipartField{"file", "content"}, multipartField{"meta", string(meta)})

			recorder := httptest.NewRecorder()

			handler.Upload(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", recorder.Code)
			}
		})
	}
}

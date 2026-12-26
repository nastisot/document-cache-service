package document

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestGet_JSONDocument(t *testing.T) {
	id := uuid.NewString()

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, documentID string) (domain.Document, error) {
			if documentID != id {
				t.Error("unexpected document ID")
			}

			return domain.Document{
				ID:       id,
				OwnerID:  42,
				Name:     "contract.json",
				MIMEType: "application/json",
			}, nil
		},

		findJSONFn: func(ctx context.Context, documentID string) ([]byte, error) {
			return []byte(`{"amount":15000}`), nil
		},
	}

	service := NewService(repository, nil, nil, 1024, 1024)

	result, err := service.Get(
		context.Background(),
		GetInput{
			ViewerID:   42,
			DocumentID: id,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.HasFile || result.File != nil {
		t.Error("unexpected file")
	}

	if result.MIMEType != "application/json" {
		t.Error("unexpected MIME type")
	}

	if string(result.JSONData) != `{"amount":15000}` {
		t.Error("unexpected JSON content")
	}
}

func TestGet_FileDocument(t *testing.T) {
	id := uuid.NewString()
	size := int64(11)

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, documentID string) (domain.Document, error) {
			return domain.Document{
				ID:           id,
				OwnerID:      1,
				Name:         "document.txt",
				MIMEType:     "text/plain",
				StorageKey:   &id,
				FileSize:     &size,
				GrantedUsers: []int64{42},
			}, nil
		},
	}

	storage := &fileStorageStub{
		openFn: func(ctx context.Context, key string) (io.ReadCloser, error) {
			if key != id {
				t.Error("unexpected storage key")
			}
			return io.NopCloser(strings.NewReader("hello world")), nil
		},
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	result, err := service.Get(
		context.Background(),
		GetInput{
			ViewerID:   42,
			DocumentID: id,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !result.HasFile || result.File == nil {
		t.Fatal("expected file")
	}

	defer result.File.Close()

	if result.FileSize != size || result.MIMEType != "text/plain" {
		t.Error("unexpected file metadata")
	}

	data, err := io.ReadAll(result.File)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "hello world" {
		t.Error("unexpected file content")
	}
}

func TestGet_AccessControl(t *testing.T) {
	tests := []struct {
		name    string
		viewer  int64
		public  bool
		grants  []int64
		wantErr error
	}{
		{
			name:   "owner",
			viewer: 1,
		},
		{
			name:   "public document",
			viewer: 2,
			public: true,
		},
		{
			name:   "granted user",
			viewer: 2,
			grants: []int64{2},
		},
		{
			name:    "unrelated user",
			viewer:  3,
			grants:  []int64{2},
			wantErr: domain.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contentCalls := 0

			repository := &documentRepositoryStub{
				findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
					return domain.Document{
						ID:           id,
						OwnerID:      1,
						IsPublic:     tt.public,
						GrantedUsers: tt.grants,
					}, nil
				},

				findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
					contentCalls++
					return []byte(`{"value":1}`), nil
				},
			}

			service := NewService(repository, nil, nil, 1024, 1024)

			_, err := service.Get(
				context.Background(),
				GetInput{
					ViewerID:   tt.viewer,
					DocumentID: uuid.NewString(),
				},
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantErr != nil && contentCalls != 0 {
				t.Error("unauthorized content access")
			}

			if tt.wantErr == nil && contentCalls != 1 {
				t.Error("expected one content call")
			}
		})
	}
}

func TestGet_MetadataOnlyJSON(t *testing.T) {
	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			return domain.Document{
				ID:       id,
				OwnerID:  42,
				MIMEType: "application/json",
			}, nil
		},
	}

	service := NewService(repository, nil, nil, 1024, 1024)

	result, err := service.Get(
		context.Background(),
		GetInput{
			ViewerID:     42,
			DocumentID:   uuid.NewString(),
			MetadataOnly: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.JSONData != nil || result.File != nil {
		t.Error("metadata-only result contains content")
	}
}

type trackedReadCloser struct {
	io.Reader
	closed bool
}

func (r *trackedReadCloser) Close() error {
	r.closed = true
	return nil
}

func TestGet_MetadataOnlyFile(t *testing.T) {
	id := uuid.NewString()
	size := int64(11)

	reader := &trackedReadCloser{
		Reader: strings.NewReader("hello world"),
	}

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			return domain.Document{
				ID:         id,
				OwnerID:    42,
				StorageKey: &id,
				FileSize:   &size,
				MIMEType:   "text/plain",
			}, nil
		},
	}

	storage := &fileStorageStub{
		openFn: func(ctx context.Context, key string) (io.ReadCloser, error) {
			return reader, nil
		},
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	result, err := service.Get(
		context.Background(),
		GetInput{
			ViewerID:     42,
			DocumentID:   id,
			MetadataOnly: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.File != nil {
		t.Error("HEAD must not return an open file")
	}

	if !reader.closed {
		t.Error("file must be closed")
	}

	if !result.HasFile || result.FileSize != size {
		t.Error("unexpected file metadata")
	}
}

func TestGet_InvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		input   GetInput
		wantErr error
	}{
		{
			name: "unauthorized",
			input: GetInput{
				DocumentID: uuid.NewString(),
			},
			wantErr: domain.ErrUnauthorized,
		},
		{
			name: "invalid UUID",
			input: GetInput{
				ViewerID:   42,
				DocumentID: "invalid",
			},
			wantErr: domain.ErrInvalidInput,
		},
	}

	service := NewService(nil, nil, nil, 1024, 1024)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.Get(context.Background(), tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestGet_NotFound(t *testing.T) {
	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			return domain.Document{}, domain.ErrDocumentNotFound
		},
	}

	service := NewService(repository, nil, nil, 1024, 1024)

	_, err := service.Get(
		context.Background(),
		GetInput{
			ViewerID:   42,
			DocumentID: uuid.NewString(),
		},
	)

	if !errors.Is(err, domain.ErrDocumentNotFound) {
		t.Fatalf("unexpected error: %v", err)
	}
}

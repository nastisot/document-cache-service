package document

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestUpload_JSONOnly(t *testing.T) {
	var saved domain.Document
	createCalls := 0

	repository := &documentRepositoryStub{
		createFn: func(ctx context.Context, doc domain.Document) error {
			createCalls++
			saved = doc
			return nil
		},
	}

	service := NewService(repository, nil, nil, 1024, 1024)

	doc, err := service.Upload(
		context.Background(),
		UploadInput{
			OwnerID:  1,
			Name:     "contract.json",
			JSONData: []byte(`{"amount":15000}`),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if createCalls != 1 {
		t.Fatal("document must be saved exactly once")
	}

	if _, err := uuid.Parse(doc.ID); err != nil {
		t.Fatal("invalid document ID")
	}

	if doc.HasFile() || doc.FileSize != nil {
		t.Fatal("JSON-only document must not have a file")
	}

	if doc.MIMEType != "application/json" {
		t.Error("unexpected MIME type")
	}

	if !reflect.DeepEqual(doc, saved) {
		t.Error("returned document differs from saved document")
	}
}

func TestUpload_FileWithGrants(t *testing.T) {
	var savedKey string
	var operations []string

	users := &userLookupStub{
		findFn: func(ctx context.Context, logins []string) (map[string]int64, error) {
			operations = append(operations, "lookup")

			want := []string{"alice123", "bob12345", "owner123"}

			if !reflect.DeepEqual(logins, want) {
				t.Errorf("unexpected logins: %v", logins)
			}

			return map[string]int64{
				"alice123": 2,
				"bob12345": 3,
				"owner123": 1,
			}, nil
		},
	}

	storage := &fileStorageStub{
		saveFn: func(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error) {
			operations = append(operations, "save file")
			savedKey = key

			data, err := io.ReadAll(reader)
			if err != nil {
				return 0, err
			}

			if string(data) != "file content" {
				t.Error("unexpected file content")
			}

			if maxSize != 1024 {
				t.Error("unexpected file size limit")
			}

			return int64(len(data)), nil
		},
	}

	repository := &documentRepositoryStub{
		createFn: func(ctx context.Context, doc domain.Document) error {
			operations = append(operations, "create document")

			if doc.StorageKey == nil || *doc.StorageKey != savedKey {
				t.Error("unexpected storage key")
			}

			if !reflect.DeepEqual(doc.GrantedUsers, []int64{2, 3}) {
				t.Error("unexpected granted users")
			}

			return nil
		},
	}

	service := NewService(repository, users, storage, 1024, 1024)

	doc, err := service.Upload(
		context.Background(),
		UploadInput{
			OwnerID:     1,
			Name:        "document.txt",
			MIMEType:    "text/plain",
			HasFile:     true,
			File:        strings.NewReader("file content"),
			GrantLogins: []string{"alice123", "bob12345", "alice123", "owner123"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !doc.HasFile() || doc.FileSize == nil || *doc.FileSize != 12 {
		t.Fatal("unexpected file metadata")
	}

	if doc.ID != savedKey {
		t.Error("document ID must match storage key")
	}

	wantOperations := []string{"lookup", "save file", "create document"}

	if !reflect.DeepEqual(operations, wantOperations) {
		t.Errorf("unexpected operation order: %v", operations)
	}
}

func TestUpload_CreateFailure(t *testing.T) {
	dbErr := errors.New("database failure")
	cleanupErr := errors.New("cleanup failure")

	tests := []struct {
		name       string
		createErr  error
		deleteErr  error
		wantDelete bool
	}{
		{
			name:       "confirmed failure",
			createErr:  dbErr,
			wantDelete: true,
		},
		{
			name:      "unknown commit outcome",
			createErr: domain.ErrCommitOutcomeUnknown,
		},
		{
			name:       "cleanup failure",
			createErr:  dbErr,
			deleteErr:  cleanupErr,
			wantDelete: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var savedKey string
			deleteCalls := 0

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			storage := &fileStorageStub{
				saveFn: func(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error) {
					savedKey = key
					return 12, nil
				},
				deleteFn: func(ctx context.Context, key string) error {
					deleteCalls++

					if key != savedKey {
						t.Error("wrong file selected for cleanup")
					}

					if ctx.Err() != nil {
						t.Error("cleanup context must be active")
					}

					return tt.deleteErr
				},
			}

			repository := &documentRepositoryStub{
				createFn: func(ctx context.Context, doc domain.Document) error {
					cancel()
					return tt.createErr
				},
			}

			service := NewService(repository, nil, storage, 1024, 1024)

			_, err := service.Upload(
				ctx,
				UploadInput{
					OwnerID:  1,
					Name:     "document.txt",
					MIMEType: "text/plain",
					HasFile:  true,
					File:     strings.NewReader("file content"),
				},
			)

			if !errors.Is(err, tt.createErr) {
				t.Fatalf("unexpected error: %v", err)
			}

			wantCalls := 0
			if tt.wantDelete {
				wantCalls = 1
			}

			if deleteCalls != wantCalls {
				t.Errorf("delete calls = %d, want %d", deleteCalls, wantCalls)
			}

			if tt.deleteErr != nil && !errors.Is(err, tt.deleteErr) {
				t.Error("cleanup error was lost")
			}
		})
	}
}

func TestUpload_StorageFailure(t *testing.T) {
	storageErr := errors.New("disk unavailable")

	storage := &fileStorageStub{
		saveFn: func(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error) {
			return 0, storageErr
		},
	}

	repository := &documentRepositoryStub{
		createFn: func(ctx context.Context, doc domain.Document) error {
			t.Fatal("repository must not be called")
			return nil
		},
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	_, err := service.Upload(
		context.Background(),
		UploadInput{
			OwnerID:  1,
			Name:     "document.txt",
			MIMEType: "text/plain",
			HasFile:  true,
			File:     strings.NewReader("file content"),
		},
	)

	if !errors.Is(err, storageErr) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpload_UnknownGrantedUser(t *testing.T) {
	users := &userLookupStub{
		findFn: func(ctx context.Context, logins []string) (map[string]int64, error) {
			return map[string]int64{}, nil
		},
	}

	service := NewService(nil, users, nil, 1024, 1024)

	_, err := service.Upload(
		context.Background(),
		UploadInput{
			OwnerID:     1,
			Name:        "document.txt",
			MIMEType:    "text/plain",
			HasFile:     true,
			File:        strings.NewReader("content"),
			GrantLogins: []string{"unknown123"},
		},
	)

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpload_InvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		input   UploadInput
		wantErr error
	}{
		{
			name: "empty name",
			input: UploadInput{
				JSONData: []byte(`{}`),
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "empty document",
			input: UploadInput{
				Name: "document",
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid JSON",
			input: UploadInput{
				Name:     "document",
				JSONData: []byte(`{"invalid":}`),
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "file flag mismatch",
			input: UploadInput{
				Name:    "document",
				HasFile: true,
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "JSON size exceeded",
			input: UploadInput{
				Name:     "document",
				JSONData: []byte(strings.Repeat("x", 1025)),
			},
			wantErr: domain.ErrJSONTooLarge,
		},
		{
			name: "invalid MIME type",
			input: UploadInput{
				Name:     "document",
				HasFile:  true,
				File:     strings.NewReader("content"),
				MIMEType: "invalid",
			},
			wantErr: domain.ErrInvalidInput,
		},
	}

	service := NewService(nil, nil, nil, 1024, 1024)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.input.OwnerID = 1

			_, err := service.Upload(context.Background(), tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

package document

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
	"github.com/nastisot/document-cache-service/internal/infrastructure/cache"
)

const cachedDocumentID = "550e8400-e29b-41d4-a716-446655440000"

func newCachedDocumentService(t *testing.T, repository DocumentRepository, storage FileStorage) *Service {
	t.Helper()

	metadataCache, err := cache.NewLRU[string, domain.Document](32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	contentCache, err := cache.NewLRU[string, []byte](32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	service.SetCaches(Caches{
		Metadata:       metadataCache,
		Content:        contentCache,
		MaxContentSize: 64,
	})

	return service
}

func TestDocumentCache_JSONHit(t *testing.T) {
	var metadataCalls int
	var jsonCalls int

	payload := []byte(`{"amount":15000}`)

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			metadataCalls++

			return domain.Document{
				ID:      id,
				OwnerID: 42,
				Name:    "contract.json",
			}, nil
		},
		findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
			jsonCalls++

			return payload, nil
		},
	}

	service := newCachedDocumentService(t, repository, nil)

	input := GetInput{
		ViewerID:   42,
		DocumentID: cachedDocumentID,
	}

	for i := 0; i < 3; i++ {
		result, err := service.Get(context.Background(), input)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(result.JSONData, payload) {
			t.Fatal("unexpected JSON content")
		}
	}

	if metadataCalls != 1 || jsonCalls != 1 {
		t.Fatalf("metadata calls = %d, JSON calls = %d; want 1 each", metadataCalls, jsonCalls)
	}
}

func TestDocumentCache_AccessDenied(t *testing.T) {
	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			return domain.Document{
				ID:       id,
				OwnerID:  42,
				IsPublic: false,
			}, nil
		},
		findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
			return []byte(`{"private":true}`), nil
		},
	}

	service := newCachedDocumentService(t, repository, nil)
	ctx := context.Background()

	_, err := service.Get(ctx, GetInput{
		ViewerID:   42,
		DocumentID: cachedDocumentID,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := service.Get(ctx, GetInput{
		ViewerID:   43,
		DocumentID: cachedDocumentID,
	})

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}

	if len(result.JSONData) != 0 || result.File != nil {
		t.Fatal("private content leaked through cache")
	}
}

func TestDocumentCache_FileSizePolicy(t *testing.T) {
	tests := []struct {
		name      string
		size      int
		wantOpens int
	}{
		{
			name:      "small file",
			size:      32,
			wantOpens: 1,
		},
		{
			name:      "exact cache limit",
			size:      64,
			wantOpens: 1,
		},
		{
			name:      "large file",
			size:      65,
			wantOpens: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var openCalls int

			payload := bytes.Repeat([]byte("a"), tt.size)

			key := cachedDocumentID
			size := int64(len(payload))

			repository := &documentRepositoryStub{
				findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
					return domain.Document{
						ID:         id,
						OwnerID:    42,
						Name:       "document.txt",
						MIMEType:   "text/plain",
						StorageKey: &key,
						FileSize:   &size,
					}, nil
				},
			}

			storage := &fileStorageStub{
				openFn: func(ctx context.Context, key string) (io.ReadCloser, error) {
					openCalls++

					return io.NopCloser(bytes.NewReader(payload)), nil
				},
			}

			service := newCachedDocumentService(t, repository, storage)

			for i := 0; i < 3; i++ {
				result, err := service.Get(
					context.Background(),
					GetInput{
						ViewerID:   42,
						DocumentID: cachedDocumentID,
					},
				)
				if err != nil {
					t.Fatal(err)
				}

				data, err := io.ReadAll(result.File)
				closeErr := result.File.Close()

				if err != nil {
					t.Fatal(err)
				}
				if closeErr != nil {
					t.Fatal(closeErr)
				}

				if !bytes.Equal(data, payload) {
					t.Fatal("unexpected file content")
				}
			}

			if openCalls != tt.wantOpens {
				t.Fatalf("storage opens = %d, want %d", openCalls, tt.wantOpens)
			}
		})
	}
}

func TestDocumentCache_HeadSkipsJSON(t *testing.T) {
	var metadataCalls int

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			metadataCalls++

			return domain.Document{
				ID:      id,
				OwnerID: 42,
			}, nil
		},
		findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
			t.Fatal("HEAD must not load JSON content")
			return nil, nil
		},
	}

	service := newCachedDocumentService(t, repository, nil)

	for i := 0; i < 2; i++ {
		result, err := service.Get(
			context.Background(),
			GetInput{
				ViewerID:     42,
				DocumentID:   cachedDocumentID,
				MetadataOnly: true,
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		if len(result.JSONData) != 0 {
			t.Fatal("unexpected JSON content")
		}
	}

	if metadataCalls != 1 {
		t.Fatalf("metadata calls = %d, want 1", metadataCalls)
	}
}

func TestDocumentCache_DeleteInvalidation(t *testing.T) {
	deleted := false

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			if deleted {
				return domain.Document{}, domain.ErrDocumentNotFound
			}

			return domain.Document{
				ID:      id,
				OwnerID: 42,
			}, nil
		},
		findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
			return []byte(`{"amount":15000}`), nil
		},
		deleteFn: func(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
			deleted = true

			return domain.Document{
				ID:      id,
				OwnerID: ownerID,
			}, nil
		},
	}

	service := newCachedDocumentService(t, repository, nil)
	ctx := context.Background()

	input := GetInput{
		ViewerID:   42,
		DocumentID: cachedDocumentID,
	}

	if _, err := service.Get(ctx, input); err != nil {
		t.Fatal(err)
	}

	if _, ok := service.caches.Metadata.Get(cachedDocumentID); !ok {
		t.Fatal("metadata cache was not populated")
	}

	if _, ok := service.caches.Content.Get(cachedDocumentID); !ok {
		t.Fatal("content cache was not populated")
	}

	err := service.Delete(ctx, DeleteInput{
		OwnerID:    42,
		DocumentID: cachedDocumentID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := service.caches.Metadata.Get(cachedDocumentID); ok {
		t.Fatal("metadata cache was not invalidated")
	}

	if _, ok := service.caches.Content.Get(cachedDocumentID); ok {
		t.Fatal("content cache was not invalidated")
	}

	_, err = service.Get(ctx, input)

	if !errors.Is(err, domain.ErrDocumentNotFound) {
		t.Fatalf("expected document not found, got %v", err)
	}
}

func TestDocumentCache_ConcurrentDelete(t *testing.T) {
	var deleted atomic.Bool

	loading := make(chan struct{})
	release := make(chan struct{})
	getDone := make(chan error, 1)
	deleteDone := make(chan error, 1)

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			if deleted.Load() {
				return domain.Document{}, domain.ErrDocumentNotFound
			}

			return domain.Document{
				ID:      id,
				OwnerID: 42,
			}, nil
		},
		findJSONFn: func(ctx context.Context, id string) ([]byte, error) {
			close(loading)
			<-release

			return []byte(`{"amount":15000}`), nil
		},
		deleteFn: func(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
			deleted.Store(true)

			return domain.Document{
				ID:      id,
				OwnerID: ownerID,
			}, nil
		},
	}

	service := newCachedDocumentService(t, repository, nil)
	ctx := context.Background()

	input := GetInput{
		ViewerID:   42,
		DocumentID: cachedDocumentID,
	}

	go func() {
		_, err := service.Get(ctx, input)
		getDone <- err
	}()

	<-loading

	go func() {
		deleteDone <- service.Delete(
			ctx,
			DeleteInput{
				OwnerID:    42,
				DocumentID: cachedDocumentID,
			},
		)
	}()

	close(release)

	if err := <-getDone; err != nil {
		t.Fatal(err)
	}

	if err := <-deleteDone; err != nil {
		t.Fatal(err)
	}

	if _, ok := service.caches.Metadata.Get(cachedDocumentID); ok {
		t.Fatal("stale metadata in cache")
	}

	if _, ok := service.caches.Content.Get(cachedDocumentID); ok {
		t.Fatal("stale content in cache")
	}

	_, err := service.Get(ctx, input)
	if !errors.Is(err, domain.ErrDocumentNotFound) {
		t.Fatalf("expected document not found, got %v", err)
	}
}

func TestDocumentCache_HeadUsesCachedFile(t *testing.T) {
	var openCalls int

	payload := []byte("document content")
	key := cachedDocumentID
	size := int64(len(payload))

	repository := &documentRepositoryStub{
		findMetadataFn: func(ctx context.Context, id string) (domain.Document, error) {
			return domain.Document{
				ID:         id,
				OwnerID:    42,
				Name:       "document.txt",
				MIMEType:   "text/plain",
				StorageKey: &key,
				FileSize:   &size,
			}, nil
		},
	}

	storage := &fileStorageStub{
		openFn: func(ctx context.Context, key string) (io.ReadCloser, error) {
			openCalls++

			return io.NopCloser(bytes.NewReader(payload)), nil
		},
	}

	service := newCachedDocumentService(t, repository, storage)
	ctx := context.Background()

	input := GetInput{
		ViewerID:   42,
		DocumentID: cachedDocumentID,
	}

	result, err := service.Get(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	if err := result.File.Close(); err != nil {
		t.Fatal(err)
	}

	input.MetadataOnly = true

	result, err = service.Get(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	if result.File != nil {
		t.Fatal("HEAD must not return file content")
	}

	if result.FileSize != size {
		t.Fatalf("file size = %d, want %d", result.FileSize, size)
	}

	if openCalls != 1 {
		t.Fatalf("storage opens = %d, want 1", openCalls)
	}
}

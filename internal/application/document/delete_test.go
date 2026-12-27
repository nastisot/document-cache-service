package document

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestDelete_Success(t *testing.T) {
	for _, hasFile := range []bool{false, true} {
		name := "JSON"
		if hasFile {
			name = "file"
		}

		t.Run(name, func(t *testing.T) {
			id := uuid.NewString()
			storageCalls := 0

			repository := &documentRepositoryStub{
				deleteFn: func(ctx context.Context, documentID string, ownerID int64) (domain.Document, error) {
					if documentID != id || ownerID != 42 {
						t.Error("unexpected delete parameters")
					}

					doc := domain.Document{
						ID:      id,
						OwnerID: 42,
					}

					if hasFile {
						doc.StorageKey = &id
					}

					return doc, nil
				},
			}

			storage := &fileStorageStub{
				deleteFn: func(ctx context.Context, key string) error {
					storageCalls++

					if key != id {
						t.Error("unexpected storage key")
					}

					return nil
				},
			}

			service := NewService(repository, nil, storage, 1024, 1024)

			err := service.Delete(
				context.Background(),
				DeleteInput{
					OwnerID:    42,
					DocumentID: id,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			wantCalls := 0
			if hasFile {
				wantCalls = 1
			}

			if storageCalls != wantCalls {
				t.Errorf("storage calls = %d, want %d", storageCalls, wantCalls)
			}
		})
	}
}

func TestDelete_RepositoryError(t *testing.T) {
	for _, repositoryErr := range []error{domain.ErrForbidden, domain.ErrDocumentNotFound, errors.New("database unavailable")} {
		t.Run(repositoryErr.Error(), func(t *testing.T) {
			repository := &documentRepositoryStub{
				deleteFn: func(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
					return domain.Document{}, repositoryErr
				},
			}

			service := NewService(repository, nil, nil, 1024, 1024)

			err := service.Delete(
				context.Background(),
				DeleteInput{
					OwnerID:    42,
					DocumentID: uuid.NewString(),
				},
			)

			if !errors.Is(err, repositoryErr) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDelete_StorageFailure(t *testing.T) {
	id := uuid.NewString()

	repository := &documentRepositoryStub{
		deleteFn: func(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
			return domain.Document{
				ID:         id,
				OwnerID:    ownerID,
				StorageKey: &id,
			}, nil
		},
	}

	storageCalls := 0

	storage := &fileStorageStub{
		deleteFn: func(ctx context.Context, key string) error {
			storageCalls++
			return errors.New("storage unavailable")
		},
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	err := service.Delete(
		context.Background(),
		DeleteInput{
			OwnerID:    42,
			DocumentID: id,
		},
	)

	if err != nil {
		t.Fatalf("document was already deleted: %v", err)
	}

	if storageCalls != 1 {
		t.Error("expected one cleanup attempt")
	}
}

func TestDelete_CleanupAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	id := uuid.NewString()

	repository := &documentRepositoryStub{
		deleteFn: func(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
			cancel()
			return domain.Document{
				ID:         id,
				OwnerID:    ownerID,
				StorageKey: &id,
			}, nil
		},
	}

	storageCalls := 0

	storage := &fileStorageStub{
		deleteFn: func(ctx context.Context, key string) error {
			storageCalls++

			if ctx.Err() != nil {
				t.Error("cleanup context is canceled")
			}

			if _, ok := ctx.Deadline(); !ok {
				t.Error("cleanup deadline is missing")
			}

			return nil
		},
	}

	service := NewService(repository, nil, storage, 1024, 1024)

	err := service.Delete(
		ctx,
		DeleteInput{
			OwnerID:    42,
			DocumentID: id,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if storageCalls != 1 {
		t.Error("expected file cleanup")
	}
}

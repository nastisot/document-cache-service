package document

import (
	"context"
	"io"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type documentRepositoryStub struct {
	createFn       func(context.Context, domain.Document) error
	listFn         func(context.Context, ListQuery) ([]DocumentSummary, error)
	findMetadataFn func(context.Context, string) (domain.Document, error)
	findJSONFn     func(context.Context, string) ([]byte, error)
	deleteFn       func(context.Context, string, int64) (domain.Document, error)
}

func (s *documentRepositoryStub) Create(ctx context.Context, doc domain.Document) error {
	return s.createFn(ctx, doc)
}

func (s *documentRepositoryStub) List(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
	return s.listFn(ctx, query)
}

func (s *documentRepositoryStub) FindMetadata(ctx context.Context, id string) (domain.Document, error) {
	return s.findMetadataFn(ctx, id)
}

func (s *documentRepositoryStub) FindJSON(ctx context.Context, id string) ([]byte, error) {
	return s.findJSONFn(ctx, id)
}

func (s *documentRepositoryStub) Delete(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
	return s.deleteFn(ctx, id, ownerID)
}

type userLookupStub struct {
	findFn func(context.Context, []string) (map[string]int64, error)
}

func (s *userLookupStub) FindIDsByLogins(ctx context.Context, logins []string) (map[string]int64, error) {
	return s.findFn(ctx, logins)
}

type fileStorageStub struct {
	saveFn   func(context.Context, string, io.Reader, int64) (int64, error)
	deleteFn func(context.Context, string) error
	openFn   func(context.Context, string) (io.ReadCloser, error)
}

func (s *fileStorageStub) Save(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error) {
	return s.saveFn(ctx, key, reader, maxSize)
}

func (s *fileStorageStub) Delete(ctx context.Context, key string) error {
	return s.deleteFn(ctx, key)
}

func (s *fileStorageStub) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.openFn(ctx, key)
}

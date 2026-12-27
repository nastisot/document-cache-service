package document

import (
	"context"
	"io"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc domain.Document) error
	List(ctx context.Context, query ListQuery) ([]DocumentSummary, error)
	FindMetadata(ctx context.Context, id string) (domain.Document, error)
	FindJSON(ctx context.Context, id string) ([]byte, error)
	Delete(ctx context.Context, id string, ownerID int64) (domain.Document, error)
}

type UserLookup interface {
	FindIDsByLogins(ctx context.Context, logins []string) (map[string]int64, error)
}

type FileStorage interface {
	Save(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error)
	Delete(ctx context.Context, key string) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
}

type Cache[K comparable, V any] interface {
	Get(key K) (V, bool)
	Add(key K, value V)
	Remove(key K)
}

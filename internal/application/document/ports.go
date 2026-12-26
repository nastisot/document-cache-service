package document

import (
	"context"
	"io"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc domain.Document) error
}

type UserLookup interface {
	FindIDsByLogins(ctx context.Context, logins []string) (map[string]int64, error)
}

type FileStorage interface {
	Save(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error)
	Delete(ctx context.Context, key string) error
}

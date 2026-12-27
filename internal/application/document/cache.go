package document

import (
	"fmt"
	"strconv"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

const maxListCacheEntrySize = 256 << 10

type ListCacheKey struct {
	ViewerID   int64
	OwnerID    int64
	Filter     FilterField
	Value      string
	Limit      int
	Generation uint64
}

func newListCacheKey(query ListQuery, generation uint64) ListCacheKey {
	key := ListCacheKey{
		ViewerID:   query.ViewerID,
		OwnerID:    query.OwnerID,
		Filter:     query.Filter.Field,
		Limit:      query.Limit,
		Generation: generation,
	}

	switch value := query.Filter.Value.(type) {
	case string:
		key.Value = value

	case bool:
		key.Value = strconv.FormatBool(value)

	case time.Time:
		key.Value = value.UTC().Format(time.RFC3339Nano)
	}

	return key
}

type Caches struct {
	List     Cache[ListCacheKey, []DocumentSummary]
	Metadata Cache[string, domain.Document]
	Content  Cache[string, []byte]

	MaxContentSize int64
}

func (s *Service) invalidateLists(ownerID int64) {
	if s.caches.List == nil {
		return
	}
	s.generations.Increment(ownerID)
}

func (k ListCacheKey) flightKey() string {
	return fmt.Sprintf("%d:%d:%q:%q:%d:%d", k.ViewerID, k.OwnerID, string(k.Filter), k.Value, k.Limit, k.Generation)
}

func (s *Service) invalidateDocument(id string) {
	if s.caches.Metadata != nil {
		s.caches.Metadata.Remove(id)
	}
	if s.caches.Content != nil {
		s.caches.Content.Remove(id)
	}
}

func estimateListSize(docs []DocumentSummary) int64 {
	var size int64

	for _, doc := range docs {
		size += 128

		size += int64(len(doc.ID))
		size += int64(len(doc.Name))
		size += int64(len(doc.MIMEType))

		for _, grant := range doc.Grants {
			size += 16 + int64(len(grant))
		}
	}

	return size
}

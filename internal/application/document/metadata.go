package document

import (
	"context"
	"fmt"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) getMetadata(ctx context.Context, id string) (domain.Document, error) {
	if s.caches.Metadata == nil {
		return s.loadMetadata(ctx, id)
	}

	if doc, ok := s.caches.Metadata.Get(id); ok {
		return doc, nil
	}

	value, err, _ := s.metadataFlight.Do(
		id,
		func() (any, error) {
			if doc, ok := s.caches.Metadata.Get(id); ok {
				return doc, nil
			}

			loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()

			doc, err := s.loadMetadata(loadCtx, id)
			if err != nil {
				return nil, err
			}

			s.caches.Metadata.Add(id, doc)
			return doc, nil
		},
	)
	if err != nil {
		return domain.Document{}, err
	}

	return value.(domain.Document), nil
}

func (s *Service) loadMetadata(ctx context.Context, id string) (domain.Document, error) {
	doc, err := s.documents.FindMetadata(ctx, id)
	if err != nil {
		return domain.Document{}, fmt.Errorf("get document metadata: %w", err)
	}
	return doc, nil
}

package document

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) getContent(ctx context.Context, id string, load func(context.Context) ([]byte, error)) ([]byte, error) {
	if s.caches.Content == nil {
		return load(ctx)
	}

	if data, ok := s.caches.Content.Get(id); ok {
		return data, nil
	}

	value, err, _ := s.contentFlight.Do(
		id,
		func() (any, error) {
			if data, ok := s.caches.Content.Get(id); ok {
				return data, nil
			}

			loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()

			data, err := load(loadCtx)
			if err != nil {
				return nil, err
			}

			if int64(len(data)) <= s.caches.MaxContentSize {
				s.caches.Content.Add(id, data)
			}
			return data, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return value.([]byte), nil
}

func (s *Service) getJSON(ctx context.Context, id string) ([]byte, error) {
	return s.getContent(ctx, id,
		func(loadCtx context.Context) ([]byte, error) {
			data, err := s.documents.FindJSON(loadCtx, id)
			if err != nil {
				return nil, fmt.Errorf(
					"get document JSON: %w",
					err,
				)
			}

			return data, nil
		},
	)
}

func (s *Service) getSmallFile(ctx context.Context, doc domain.Document) ([]byte, error) {
	return s.getContent(ctx, doc.ID,
		func(loadCtx context.Context) ([]byte, error) {
			file, err := s.storage.Open(loadCtx, *doc.StorageKey)
			if err != nil {
				return nil, fmt.Errorf("open document content: %w", err)
			}
			defer file.Close()

			data, err := io.ReadAll(io.LimitReader(file, s.caches.MaxContentSize+1))
			if err != nil {
				return nil, fmt.Errorf("read document content: %w", err)
			}

			if int64(len(data)) != *doc.FileSize {
				return nil, fmt.Errorf("document file size mismatch")
			}

			return data, nil
		},
	)
}

package document

import (
	"context"
	"fmt"
	"time"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) List(ctx context.Context, input ListInput) ([]DocumentSummary, error) {
	if input.ViewerID <= 0 {
		return nil, domain.ErrUnauthorized
	}

	limit := input.Limit

	if limit == 0 {
		limit = defaultListLimit
	}

	if limit < 1 || limit > maxListLimit {
		return nil, fmt.Errorf("%w: invalid list limit", domain.ErrInvalidInput)
	}

	filter, err := parseFilter(input.Key, input.Value)
	if err != nil {
		return nil, err
	}

	ownerID, err := s.resolveOwner(ctx, input.ViewerID, input.OwnerLogin)
	if err != nil {
		return nil, err
	}

	query := ListQuery{
		ViewerID: input.ViewerID,
		OwnerID:  ownerID,
		Filter:   filter,
		Limit:    limit,
	}

	return s.listDocuments(ctx, query)
}

func (s *Service) resolveOwner(ctx context.Context, viewerID int64, login string) (int64, error) {
	if login == "" {
		return viewerID, nil
	}

	if !loginPattern.MatchString(login) {
		return 0, fmt.Errorf("%w: invalid owner login", domain.ErrInvalidInput)
	}

	users, err := s.users.FindIDsByLogins(ctx, []string{login})
	if err != nil {
		return 0, fmt.Errorf("resolve document owner: %w", err)
	}

	ownerID, exists := users[login]
	if !exists {
		return 0, domain.ErrUserNotFound
	}

	return ownerID, nil
}

func (s *Service) listDocuments(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
	if s.caches.List == nil {
		return s.loadDocuments(ctx, query)
	}

	generation := s.generations.Current(query.OwnerID)
	key := newListCacheKey(query, generation)

	if docs, ok := s.caches.List.Get(key); ok {
		return docs, nil
	}

	resultCh := s.listFlight.DoChan(
		key.flightKey(),
		func() (any, error) {
			if docs, ok := s.caches.List.Get(key); ok {
				return docs, nil
			}

			loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()

			docs, err := s.loadDocuments(loadCtx, query)
			if err != nil {
				return nil, err
			}

			if estimateListSize(docs) <= maxListCacheEntrySize {
				s.caches.List.Add(key, docs)
			}
			return docs, nil
		},
	)

	select {
	case <-ctx.Done():
		return nil, ctx.Err()

	case result := <-resultCh:
		if result.Err != nil {
			return nil, result.Err
		}

		return result.Val.([]DocumentSummary), nil
	}
}

func (s *Service) loadDocuments(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
	docs, err := s.documents.List(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	if docs == nil {
		docs = []DocumentSummary{}
	}

	return docs, nil
}

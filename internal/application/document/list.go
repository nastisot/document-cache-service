package document

import (
	"context"
	"fmt"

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

	documents, err := s.documents.List(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}

	if documents == nil {
		documents = []DocumentSummary{}
	}

	return documents, nil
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

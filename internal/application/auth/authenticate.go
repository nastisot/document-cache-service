package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) Authenticate(ctx context.Context, token string) (int64, error) {
	if token == "" || len(token) > 256 {
		return 0, domain.ErrUnauthorized
	}

	tokenHash := s.tokens.Hash(token)

	session, err := s.sessions.FindActive(ctx, tokenHash)
	if errors.Is(err, domain.ErrSessionNotFound) {
		return 0, domain.ErrUnauthorized
	}

	if err != nil {
		return 0, fmt.Errorf("authenticate session: %w", err)
	}

	return session.UserID, nil
}

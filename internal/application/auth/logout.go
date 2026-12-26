package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" || len(token) > 256 {
		return domain.ErrInvalidInput
	}

	tokenHash := s.tokens.Hash(token)

	err := s.sessions.DeleteActive(ctx, tokenHash)
	if errors.Is(err, domain.ErrSessionNotFound) {
		return domain.ErrUnauthorized
	}

	if err != nil {
		return fmt.Errorf("logout session: %w", err)
	}

	return nil
}

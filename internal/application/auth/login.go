package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type LoginInput struct {
	Login    string
	Password string
}

func (s *Service) Login(ctx context.Context, input LoginInput) (string, error) {
	if input.Login == "" || input.Password == "" {
		return "", fmt.Errorf("%w: login and password are required", domain.ErrInvalidInput)
	}

	if len(input.Login) > 64 || len(input.Password) > 512 {
		return "", domain.ErrInvalidInput
	}

	user, err := s.users.FindByLogin(ctx, input.Login)
	if errors.Is(err, domain.ErrUserNotFound) {
		return "", domain.ErrUnauthorized
	}

	if err != nil {
		return "", fmt.Errorf("find user: %w", err)
	}

	valid, err := s.hasher.Verify(input.Password, user.PasswordHash)
	if err != nil {
		return "", fmt.Errorf("verify password: %w", err)
	}

	if !valid {
		return "", domain.ErrUnauthorized
	}

	token, err := s.tokens.Generate()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	now := s.clock.Now()

	session := domain.Session{
		TokenHash: s.tokens.Hash(token),
		UserID:    user.ID,
		CreatedAt: now,
		ExpiresAt: now.Add(s.sessionTTL),
	}

	if err := s.sessions.Create(ctx, session); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	return token, nil
}

package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type RegisterInput struct {
	AdminToken string
	Login      string
	Password   string
}

func (s *Service) Register(ctx context.Context, input RegisterInput) error {
	expectedToken := sha256.Sum256([]byte(s.adminToken))
	actualToken := sha256.Sum256([]byte(input.AdminToken))

	if subtle.ConstantTimeCompare(expectedToken[:], actualToken[:]) != 1 {
		return domain.ErrUnauthorized
	}

	if err := validateLogin(input.Login); err != nil {
		return err
	}

	if err := validatePassword(input.Password); err != nil {
		return err
	}

	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		Login:        input.Login,
		PasswordHash: passwordHash,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return fmt.Errorf("register user: %w", err)
	}

	return nil
}

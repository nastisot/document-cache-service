package auth

import "time"

type Service struct {
	users      UserRepository
	sessions   SessionRepository
	hasher     PasswordHasher
	tokens     TokenProvider
	clock      Clock
	adminToken string
	sessionTTL time.Duration
}

func NewService(
	users UserRepository,
	sessions SessionRepository,
	hasher PasswordHasher,
	tokens TokenProvider,
	clock Clock,
	adminToken string,
	sessionTTL time.Duration,
) *Service {
	return &Service{
		users:      users,
		sessions:   sessions,
		hasher:     hasher,
		tokens:     tokens,
		clock:      clock,
		adminToken: adminToken,
		sessionTTL: sessionTTL,
	}
}

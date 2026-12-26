package document

import (
	"context"
	"fmt"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func (s *Service) resolveGrants(ctx context.Context, ownerID int64, logins []string) ([]int64, error) {
	if len(logins) == 0 {
		return nil, nil
	}

	uniqueLogins := make([]string, 0, len(logins))
	seen := make(map[string]struct{}, len(logins))

	for _, login := range logins {
		if _, exists := seen[login]; exists {
			continue
		}

		seen[login] = struct{}{}
		uniqueLogins = append(uniqueLogins, login)
	}

	users, err := s.users.FindIDsByLogins(ctx, uniqueLogins)
	if err != nil {
		return nil, fmt.Errorf("resolve granted users: %w", err)
	}

	grantedUsers := make([]int64, 0, len(uniqueLogins))

	for _, login := range uniqueLogins {
		userID, exists := users[login]
		if !exists {
			return nil, fmt.Errorf("%w: granted user not found", domain.ErrInvalidInput)
		}

		if userID == ownerID {
			continue
		}

		grantedUsers = append(grantedUsers, userID)
	}

	return grantedUsers, nil
}

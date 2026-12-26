package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{
		pool: pool,
	}
}

func (r *SessionRepository) Create(ctx context.Context, session domain.Session) error {
	const query = `
		INSERT INTO sessions (token_hash, user_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.pool.Exec(ctx, query, session.TokenHash[:], session.UserID, session.CreatedAt, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}

	return nil
}

func (r *SessionRepository) FindActive(ctx context.Context, tokenHash [32]byte) (domain.Session, error) {
	const query = `
		SELECT user_id, created_at, expires_at
		FROM sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`

	session := domain.Session{
		TokenHash: tokenHash,
	}

	err := r.pool.QueryRow(ctx, query, tokenHash[:]).Scan(
		&session.UserID,
		&session.CreatedAt,
		&session.ExpiresAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, domain.ErrSessionNotFound
	}

	if err != nil {
		return domain.Session{}, fmt.Errorf("find session: %w", err)
	}

	return session, nil
}

func (r *SessionRepository) DeleteActive(ctx context.Context, tokenHash [32]byte) error {
	const query = `
		DELETE FROM sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`

	result, err := r.pool.Exec(ctx, query, tokenHash[:])
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrSessionNotFound
	}

	return nil
}

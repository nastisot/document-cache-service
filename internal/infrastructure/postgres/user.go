package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) error {
	const query = `
		INSERT INTO users (login, password_hash)
		VALUES ($1, $2)
	`

	_, err := r.pool.Exec(ctx, query, user.Login, user.PasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_login_key" {
			return domain.ErrUserAlreadyExists
		}

		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (r *UserRepository) FindByLogin(ctx context.Context, login string) (domain.User, error) {
	const query = `
		SELECT id, login, password_hash, created_at
		FROM users
		WHERE login = $1
	`

	var user domain.User

	err := r.pool.QueryRow(ctx, query, login).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}

	if err != nil {
		return domain.User{}, fmt.Errorf("find user by login: %w", err)
	}

	return user, nil
}

func (r *UserRepository) FindIDsByLogins(ctx context.Context, logins []string) (map[string]int64, error) {
	result := make(map[string]int64, len(logins))

	if len(logins) == 0 {
		return result, nil
	}

	const query = `
		SELECT login, id
		FROM users
		WHERE login = ANY($1)
	`

	rows, err := r.pool.Query(ctx, query, logins)
	if err != nil {
		return nil, fmt.Errorf("find users by logins: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var login string
		var id int64

		if err := rows.Scan(&login, &id); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		result[login] = id
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return result, nil
}

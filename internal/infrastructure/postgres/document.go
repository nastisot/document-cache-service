package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type DocumentRepository struct {
	pool *pgxpool.Pool
}

func NewDocumentRepository(pool *pgxpool.Pool) *DocumentRepository {
	return &DocumentRepository{
		pool: pool,
	}
}

func (r *DocumentRepository) Create(ctx context.Context, doc domain.Document) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin document transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	const insertDocument = `
		INSERT INTO documents (id, owner_id, name, mime_type, is_public, json_data, storage_key, file_size, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err = tx.Exec(
		ctx,
		insertDocument,
		doc.ID,
		doc.OwnerID,
		doc.Name,
		doc.MIMEType,
		doc.IsPublic,
		doc.JSONData,
		doc.StorageKey,
		doc.FileSize,
		doc.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert document: %w", err)
	}

	if len(doc.GrantedUsers) > 0 {
		const insertGrants = `
			INSERT INTO document_grants (document_id, user_id)
			SELECT $1::uuid, user_id
			FROM unnest($2::bigint[]) AS g(user_id)
		`

		_, err := tx.Exec(ctx, insertGrants, doc.ID, doc.GrantedUsers)
		if err != nil {
			return fmt.Errorf("insert document grants: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		if errors.Is(err, pgx.ErrTxCommitRollback) {
			return fmt.Errorf("commit rolled back: %w", err)
		}

		return fmt.Errorf("%w: %w", domain.ErrCommitOutcomeUnknown, err)
	}

	return nil
}

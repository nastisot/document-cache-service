package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func (r *DocumentRepository) Delete(ctx context.Context, id string, ownerID int64) (domain.Document, error) {
	const query = `
        DELETE FROM documents
        WHERE id = $1 AND owner_id = $2
        RETURNING id, owner_id, storage_key
    `

	var doc domain.Document

	err := r.pool.QueryRow(ctx, query, id, ownerID).Scan(&doc.ID, &doc.OwnerID, &doc.StorageKey)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Document{}, r.resolveDeleteError(ctx, id)
	}

	if err != nil {
		return domain.Document{}, fmt.Errorf("delete document: %w", err)
	}

	return doc, nil
}

func (r *DocumentRepository) resolveDeleteError(ctx context.Context, id string) error {
	const query = `
        SELECT EXISTS (
            SELECT 1
            FROM documents
            WHERE id = $1
        )
    `

	var exists bool

	err := r.pool.QueryRow(ctx, query, id).Scan(&exists)

	if err != nil {
		return fmt.Errorf("check document existence: %w", err)
	}
	if !exists {
		return domain.ErrDocumentNotFound
	}

	return domain.ErrForbidden
}

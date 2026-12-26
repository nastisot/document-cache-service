package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func (r *DocumentRepository) FindMetadata(ctx context.Context, id string) (domain.Document, error) {
	const query = `
		SELECT d.id, d.owner_id, d.name, d.mime_type, d.is_public, d.storage_key, d.file_size, d.created_at,
			ARRAY(
				SELECT g.user_id
				FROM document_grants g
				WHERE g.document_id = d.id
			)
		FROM documents d
		WHERE d.id = $1
	`

	var doc domain.Document

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&doc.ID,
		&doc.OwnerID,
		&doc.Name,
		&doc.MIMEType,
		&doc.IsPublic,
		&doc.StorageKey,
		&doc.FileSize,
		&doc.CreatedAt,
		&doc.GrantedUsers,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Document{}, domain.ErrDocumentNotFound
	}

	if err != nil {
		return domain.Document{}, fmt.Errorf("find document metadata: %w", err)
	}

	return doc, nil
}

func (r *DocumentRepository) FindJSON(ctx context.Context, id string) ([]byte, error) {
	const query = `
		SELECT json_data
		FROM documents
		WHERE id = $1
	`

	var data []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(&data)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrDocumentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find document JSON: %w", err)
	}

	if data == nil {
		return nil, errors.New("document JSON content is missing")
	}

	return data, nil
}

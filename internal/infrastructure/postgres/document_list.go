package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nastisot/document-cache-service/internal/application/document"
)

func appendDocumentFilter(query *strings.Builder, args []any, filter document.DocumentFilter) ([]any, error) {
	var condition string

	switch filter.Field {
	case document.FilterNone:
		return args, nil

	case document.FilterID:
		condition = "d.id = $%d"

	case document.FilterName:
		condition = "d.name = $%d"

	case document.FilterMIME:
		condition = "d.mime_type = $%d"

	case document.FilterPublic:
		condition = "d.is_public = $%d"

	case document.FilterFile:
		condition = "(d.storage_key IS NOT NULL) = $%d"

	case document.FilterCreated:
		created, ok := filter.Value.(time.Time)
		if !ok {
			return nil, fmt.Errorf("invalid creation date filter type")
		}

		position := len(args) + 1

		fmt.Fprintf(query, " AND d.created_at >= $%d AND d.created_at < $%d", position, position+1)

		return append(args, created, created.Add(time.Second)), nil

	default:
		return nil, fmt.Errorf("unsupported document filter")
	}

	query.WriteString(" AND ")

	fmt.Fprintf(query, condition, len(args)+1)

	return append(args, filter.Value), nil
}

func (r *DocumentRepository) List(ctx context.Context, input document.ListQuery) ([]document.DocumentSummary, error) {
	var query strings.Builder

	query.WriteString(`
		WITH selected_documents AS (
			SELECT d.id, d.name, d.mime_type, d.storage_key IS NOT NULL AS has_file, d.is_public, d.created_at
			FROM documents d
			WHERE d.owner_id = $1
			  AND (
				  d.owner_id = $2
				  OR d.is_public
				  OR EXISTS (
					  SELECT 1
					  FROM document_grants g
					  WHERE g.document_id = d.id AND g.user_id = $2
				  )
			  )
	`)

	args := []any{
		input.OwnerID,
		input.ViewerID,
		input.Limit,
	}

	args, err := appendDocumentFilter(&query, args, input.Filter)
	if err != nil {
		return nil, err
	}

	query.WriteString(`
			ORDER BY d.name ASC, d.created_at DESC, d.id ASC
			LIMIT $3
		)
		SELECT sd.id, sd.name, sd.mime_type, sd.has_file, sd.is_public, sd.created_at,
			ARRAY(
				SELECT u.login::text
				FROM document_grants g
				JOIN users u ON u.id = g.user_id
				WHERE g.document_id = sd.id
				ORDER BY u.login
			) AS grants
		FROM selected_documents sd
		ORDER BY sd.name ASC, sd.created_at DESC, sd.id ASC
	`)

	rows, err := r.pool.Query(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("query documents: %w", err)
	}
	defer rows.Close()

	result := make([]document.DocumentSummary, 0)

	for rows.Next() {
		var doc document.DocumentSummary

		err := rows.Scan(
			&doc.ID,
			&doc.Name,
			&doc.MIMEType,
			&doc.HasFile,
			&doc.IsPublic,
			&doc.CreatedAt,
			&doc.Grants,
		)
		if err != nil {
			return nil, fmt.Errorf("scan document summary: %w", err)
		}

		if doc.Grants == nil {
			doc.Grants = []string{}
		}

		result = append(result, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}

	return result, nil
}

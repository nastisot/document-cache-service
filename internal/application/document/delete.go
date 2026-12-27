package document

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type DeleteInput struct {
	OwnerID    int64
	DocumentID string
}

func (s *Service) Delete(ctx context.Context, input DeleteInput) error {
	if input.OwnerID <= 0 {
		return domain.ErrUnauthorized
	}

	id, err := uuid.Parse(input.DocumentID)
	if err != nil {
		return fmt.Errorf("%w: invalid document ID", domain.ErrInvalidInput)
	}

	lock := s.locks.forID(id)
	lock.Lock()
	defer lock.Unlock()

	doc, err := s.documents.Delete(ctx, id.String(), input.OwnerID)
	if err != nil {
		if !errors.Is(err, domain.ErrForbidden) {
			s.invalidateLists(input.OwnerID)
			s.invalidateDocument(id.String())
		}
		return fmt.Errorf("delete document: %w", err)
	}
	s.invalidateLists(doc.OwnerID)
	s.invalidateDocument(id.String())

	if doc.StorageKey != nil {
		s.cleanupDeletedFile(ctx, doc)
	}

	return nil
}

func (s *Service) cleanupDeletedFile(ctx context.Context, doc domain.Document) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if err := s.storage.Delete(cleanupCtx, *doc.StorageKey); err != nil {
		s.logger.ErrorContext(
			cleanupCtx,
			"failed to remove deleted document file",
			"document_id", doc.ID,
			"storage_key", *doc.StorageKey,
			"error", err,
		)
	}
}

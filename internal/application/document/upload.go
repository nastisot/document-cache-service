package document

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type UploadInput struct {
	OwnerID     int64
	Name        string
	MIMEType    string
	IsPublic    bool
	HasFile     bool
	JSONData    []byte
	File        io.Reader
	GrantLogins []string
}

func (s *Service) Upload(ctx context.Context, input UploadInput) (domain.Document, error) {
	if input.OwnerID <= 0 {
		return domain.Document{}, domain.ErrUnauthorized
	}

	if err := s.validateUpload(input); err != nil {
		return domain.Document{}, err
	}

	grantedUsers, err := s.resolveGrants(ctx, input.OwnerID, input.GrantLogins)
	if err != nil {
		return domain.Document{}, err
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return domain.Document{}, fmt.Errorf("generate document ID: %w", err)
	}

	mimeType := input.MIMEType
	if !input.HasFile {
		mimeType = "application/json"
	}

	doc := domain.Document{
		ID:           id.String(),
		OwnerID:      input.OwnerID,
		Name:         input.Name,
		MIMEType:     mimeType,
		IsPublic:     input.IsPublic,
		JSONData:     input.JSONData,
		CreatedAt:    time.Now().UTC(),
		GrantedUsers: grantedUsers,
	}

	if input.HasFile {
		key := doc.ID

		size, err := s.storage.Save(ctx, key, input.File, s.maxFileSize)
		if err != nil {
			return domain.Document{}, fmt.Errorf("save document file: %w", err)
		}

		doc.StorageKey = &key
		doc.FileSize = &size
	}

	if err := s.documents.Create(ctx, doc); err != nil {
		if errors.Is(err, domain.ErrCommitOutcomeUnknown) {
			s.invalidateLists(doc.OwnerID)
		}

		return domain.Document{}, s.handleCreateFailure(doc, err)
	}

	s.invalidateLists(doc.OwnerID)

	return doc, nil
}

func (s *Service) handleCreateFailure(doc domain.Document, createErr error) error {
	if !doc.HasFile() {
		return fmt.Errorf("create document: %w", createErr)
	}

	if errors.Is(createErr, domain.ErrCommitOutcomeUnknown) {
		return fmt.Errorf("create document %s: file retained: %w", doc.ID, createErr)
	}

	cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.storage.Delete(cleanupCtx, *doc.StorageKey); err != nil {
		return errors.Join(fmt.Errorf("create document: %w", createErr), fmt.Errorf("cleanup document file %s: %w", doc.ID, err))
	}

	return fmt.Errorf("create document: %w", createErr)
}

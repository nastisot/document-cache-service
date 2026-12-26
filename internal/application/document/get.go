package document

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type GetInput struct {
	ViewerID     int64
	DocumentID   string
	MetadataOnly bool
}

type GetResult struct {
	Name     string
	MIMEType string
	HasFile  bool
	FileSize int64
	JSONData []byte
	File     io.ReadCloser
}

func (s *Service) Get(ctx context.Context, input GetInput) (GetResult, error) {
	if input.ViewerID <= 0 {
		return GetResult{}, domain.ErrUnauthorized
	}

	id, err := uuid.Parse(input.DocumentID)
	if err != nil {
		return GetResult{}, fmt.Errorf("%w: invalid document ID", domain.ErrInvalidInput)
	}

	doc, err := s.documents.FindMetadata(ctx, id.String())
	if err != nil {
		return GetResult{}, fmt.Errorf("get document metadata: %w", err)
	}

	if !doc.CanRead(input.ViewerID) {
		return GetResult{}, domain.ErrForbidden
	}

	result := GetResult{
		Name:     doc.Name,
		MIMEType: doc.MIMEType,
		HasFile:  doc.HasFile(),
	}

	if doc.HasFile() {
		if doc.FileSize == nil {
			return GetResult{}, fmt.Errorf("document file size is missing")
		}

		result.FileSize = *doc.FileSize

		file, err := s.storage.Open(ctx, *doc.StorageKey)
		if err != nil {
			return GetResult{}, fmt.Errorf("open document content: %w", err)
		}

		if input.MetadataOnly {
			if err := file.Close(); err != nil {
				return GetResult{}, fmt.Errorf("close document file: %w", err)
			}

			return result, nil
		}
		result.File = file

		return result, nil
	}

	result.MIMEType = "application/json"

	if input.MetadataOnly {
		return result, nil
	}

	data, err := s.documents.FindJSON(ctx, id.String())
	if err != nil {
		return GetResult{}, fmt.Errorf("get document JSON: %w", err)
	}
	result.JSONData = data

	return result, nil
}

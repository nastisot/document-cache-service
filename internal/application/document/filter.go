package document

import (
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

const (
	defaultListLimit   = 100
	maxListLimit       = 1000
	documentTimeLayout = "2006-01-02 15:04:05"
)

func parseFilter(key, value string) (DocumentFilter, error) {
	if key == "" && value == "" {
		return DocumentFilter{}, nil
	}

	if key == "" || value == "" {
		return DocumentFilter{}, fmt.Errorf("%w: both key and value are required", domain.ErrInvalidInput)
	}

	switch FilterField(key) {
	case FilterID:
		id, err := uuid.Parse(value)
		if err != nil {
			return DocumentFilter{}, fmt.Errorf("%w: invalid document ID", domain.ErrInvalidInput)
		}

		return DocumentFilter{
			Field: FilterID,
			Value: id.String(),
		}, nil

	case FilterName:
		if !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxNameLength {
			return DocumentFilter{}, fmt.Errorf("%w: invalid name filter", domain.ErrInvalidInput)
		}

		return DocumentFilter{
			Field: FilterName,
			Value: value,
		}, nil

	case FilterMIME:
		if len(value) > maxMIMELength {
			return DocumentFilter{}, fmt.Errorf("%w: invalid MIME filter", domain.ErrInvalidInput)
		}

		return DocumentFilter{
			Field: FilterMIME,
			Value: value,
		}, nil

	case FilterPublic, FilterFile:
		if value != "true" && value != "false" {
			return DocumentFilter{}, fmt.Errorf("%w: expected true or false", domain.ErrInvalidInput)
		}

		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return DocumentFilter{}, domain.ErrInvalidInput
		}

		return DocumentFilter{
			Field: FilterField(key),
			Value: parsed,
		}, nil

	case FilterCreated:
		created, err := time.Parse(documentTimeLayout, value)
		if err != nil {
			return DocumentFilter{}, fmt.Errorf("%w: invalid creation date", domain.ErrInvalidInput)
		}

		return DocumentFilter{
			Field: FilterCreated,
			Value: created.UTC(),
		}, nil

	default:
		return DocumentFilter{}, fmt.Errorf("%w: unsupported filter field", domain.ErrInvalidInput)
	}
}

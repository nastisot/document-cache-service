package document

import (
	"encoding/json"
	"fmt"
	"mime"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nastisot/document-cache-service/internal/domain"
)

const (
	maxNameLength = 255
	maxMIMELength = 255
	maxGrantCount = 100
)

var loginPattern = regexp.MustCompile(`^[a-zA-Z0-9]{8,64}$`)

func (s *Service) validateUpload(input UploadInput) error {
	if !utf8.ValidString(input.Name) || strings.TrimSpace(input.Name) == "" || utf8.RuneCountInString(input.Name) > maxNameLength {
		return fmt.Errorf("%w: invalid document name", domain.ErrInvalidInput)
	}

	for _, r := range input.Name {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: document name contains control characters", domain.ErrInvalidInput)
		}
	}

	if input.HasFile != (input.File != nil) {
		return fmt.Errorf("%w: file flag does not match file content", domain.ErrInvalidInput)
	}

	if !input.HasFile && len(input.JSONData) == 0 {
		return fmt.Errorf("%w: document must contain JSON or a file", domain.ErrInvalidInput)
	}

	if int64(len(input.JSONData)) > s.maxJSONSize {
		return domain.ErrJSONTooLarge
	}

	if len(input.JSONData) > 0 && !json.Valid(input.JSONData) {
		return fmt.Errorf("%w: invalid document JSON", domain.ErrInvalidInput)
	}

	if input.HasFile || input.MIMEType != "" {
		if len(input.MIMEType) > maxMIMELength {
			return fmt.Errorf("%w: invalid MIME type", domain.ErrInvalidInput)
		}

		mediaType, _, err := mime.ParseMediaType(input.MIMEType)
		if err != nil || !strings.Contains(mediaType, "/") || strings.Contains(mediaType, "*") {
			return fmt.Errorf("%w: invalid MIME type", domain.ErrInvalidInput)
		}
	}

	if len(input.GrantLogins) > maxGrantCount {
		return fmt.Errorf("%w: too many granted users", domain.ErrInvalidInput)
	}

	for _, login := range input.GrantLogins {
		if !loginPattern.MatchString(login) {
			return fmt.Errorf("%w: invalid grant login", domain.ErrInvalidInput)
		}
	}
	return nil
}

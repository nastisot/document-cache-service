package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"

	"github.com/nastisot/document-cache-service/internal/domain"
)

const (
	maxMetaSize       int64 = 64 << 10
	multipartOverhead int64 = 1 << 20
)

type uploadParts struct {
	meta     uploadMeta
	jsonData []byte
	file     *os.File
}

func (p *uploadParts) cleanup() {
	if p.file == nil {
		return
	}

	path := p.file.Name()

	_ = p.file.Close()
	_ = os.Remove(path)
}

func readLimited(reader io.Reader, maxSize int64, limitErr error) ([]byte, error) {
	data, err := io.ReadAll(
		io.LimitReader(reader, maxSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid multipart content", domain.ErrInvalidInput)
	}

	if int64(len(data)) > maxSize {
		return nil, limitErr
	}

	return data, nil
}

func decodeUploadMeta(data []byte) (uploadMeta, error) {
	var meta *uploadMeta

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&meta); err != nil || meta == nil {
		return uploadMeta{}, fmt.Errorf("%w: invalid document metadata", domain.ErrInvalidInput)
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return uploadMeta{}, fmt.Errorf("%w: invalid document metadata", domain.ErrInvalidInput)
	}

	return *meta, nil
}

func spoolFile(reader io.Reader, maxSize int64) (*os.File, error) {
	file, err := os.CreateTemp("", "document-upload-*")
	if err != nil {
		return nil, fmt.Errorf("create upload temporary file: %w", err)
	}

	success := false

	defer func() {
		if !success {
			_ = file.Close()
			_ = os.Remove(file.Name())
		}
	}()

	size, err := io.Copy(file, io.LimitReader(reader, maxSize+1))
	if err != nil {
		var pathErr *os.PathError

		if errors.As(err, &pathErr) {
			return nil, fmt.Errorf("write upload temporary file: %w", err)
		}

		return nil, fmt.Errorf("%w: invalid file content", domain.ErrInvalidInput)
	}

	if size > maxSize {
		return nil, domain.ErrFileTooLarge
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind upload file: %w", err)
	}

	success = true
	return file, nil
}

func parseUpload(w http.ResponseWriter, r *http.Request, maxFileSize int64, maxJSONSize int64) (*uploadParts, error) {
	const overhead = maxMetaSize + multipartOverhead

	if maxFileSize <= 0 || maxJSONSize <= 0 || maxJSONSize > math.MaxInt64-overhead || maxFileSize > math.MaxInt64-overhead-maxJSONSize {
		return nil, errors.New("invalid upload limits")
	}

	maxBodySize := maxFileSize + maxJSONSize + overhead

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)

	reader, err := r.MultipartReader()
	if err != nil {
		return nil, fmt.Errorf("%w: expected multipart/form-data", domain.ErrInvalidInput)
	}

	result := &uploadParts{}
	success := false

	defer func() {
		if !success {
			result.cleanup()
		}
	}()

	seen := make(map[string]bool, 3)

	for {
		part, err := reader.NextPart()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("%w: invalid multipart body", domain.ErrInvalidInput)
		}

		name := part.FormName()

		if seen[name] {
			return nil, fmt.Errorf("%w: duplicate multipart field", domain.ErrInvalidInput)
		}

		seen[name] = true

		switch name {
		case "meta":
			data, err := readLimited(part, maxMetaSize, fmt.Errorf("%w: metadata too large", domain.ErrInvalidInput))
			if err != nil {
				return nil, err
			}
			result.meta, err = decodeUploadMeta(data)
			if err != nil {
				return nil, err
			}

		case "json":
			result.jsonData, err = readLimited(part, maxJSONSize, domain.ErrJSONTooLarge)
			if err != nil {
				return nil, err
			}

		case "file":
			result.file, err = spoolFile(part, maxFileSize)
			if err != nil {
				return nil, err
			}

		default:
			return nil, fmt.Errorf("%w: unexpected multipart field", domain.ErrInvalidInput)
		}

		if err := part.Close(); err != nil {
			return nil, fmt.Errorf("%w: invalid multipart part", domain.ErrInvalidInput)
		}
	}

	if !seen["meta"] {
		return nil, fmt.Errorf("%w: metadata is required", domain.ErrInvalidInput)
	}

	if seen["json"] && !json.Valid(result.jsonData) {
		return nil, fmt.Errorf("%w: invalid document JSON", domain.ErrInvalidInput)
	}

	success = true
	return result, nil
}

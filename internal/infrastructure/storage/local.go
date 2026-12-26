package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) (*LocalStorage, error) {
	absolutePath, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage path: %w", err)
	}

	if err := os.MkdirAll(absolutePath, 0700); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}

	return &LocalStorage{
		root: absolutePath,
	}, nil
}

func (s *LocalStorage) pathFor(key string) (string, error) {
	id, err := uuid.Parse(key)
	if err != nil || id.String() != key {
		return "", errors.New("invalid storage key")
	}
	return filepath.Join(s.root, key), nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.reader.Read(p)
}

func (s *LocalStorage) Save(ctx context.Context, key string, reader io.Reader, maxSize int64) (int64, error) {
	if maxSize <= 0 || maxSize == math.MaxInt64 {
		return 0, errors.New("invalid file size limit")
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	finalPath, err := s.pathFor(key)
	if err != nil {
		return 0, err
	}

	tempFile, err := os.CreateTemp(s.root, ".upload-*")
	if err != nil {
		return 0, fmt.Errorf("create temporary file: %w", err)
	}

	tempPath := tempFile.Name()

	defer func() {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
	}()

	limitedReader := io.LimitReader(
		contextReader{
			ctx:    ctx,
			reader: reader,
		},
		maxSize+1,
	)

	size, err := io.Copy(tempFile, limitedReader)
	if err != nil {
		return 0, fmt.Errorf("write temporary file: %w", err)
	}

	if size > maxSize {
		return 0, domain.ErrFileTooLarge
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if err := tempFile.Sync(); err != nil {
		return 0, fmt.Errorf("sync temporary file: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return 0, fmt.Errorf("close temporary file: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if err := os.Rename(tempPath, finalPath); err != nil {
		return 0, fmt.Errorf("publish file: %w", err)
	}

	return size, nil
}

func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	path, err := s.pathFor(key)
	if err != nil {
		return err
	}

	err = os.Remove(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

func (s *LocalStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	path, err := s.pathFor(key)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open stored file: %w", err)
	}

	return file, nil
}

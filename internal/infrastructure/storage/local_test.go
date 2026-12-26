package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestLocalStorage_SaveAndDelete(t *testing.T) {
	root := t.TempDir()

	storage, err := NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}

	key := uuid.NewString()
	content := "test document"

	size, err := storage.Save(context.Background(), key, strings.NewReader(content), 1024)
	if err != nil {
		t.Fatal(err)
	}

	if size != int64(len(content)) {
		t.Errorf("size = %d, want %d", size, len(content))
	}

	path := filepath.Join(root, key)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Error("unexpected file content")
	}

	if err := storage.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("file must be deleted")
	}

	if err := storage.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
}

func TestLocalStorage_SaveSizeLimit(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr error
	}{
		{
			name:    "empty file",
			content: "",
		},
		{
			name:    "exact limit",
			content: "12345",
		},
		{
			name:    "limit exceeded",
			content: "123456",
			wantErr: domain.ErrFileTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()

			storage, err := NewLocalStorage(root)
			if err != nil {
				t.Fatal(err)
			}

			key := uuid.NewString()

			size, err := storage.Save(context.Background(), key, strings.NewReader(tt.content), 5)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			entries, err := os.ReadDir(root)
			if err != nil {
				t.Fatal(err)
			}

			if tt.wantErr != nil {
				if len(entries) != 0 {
					t.Fatal("storage must be empty after failure")
				}
				return
			}

			if size != int64(len(tt.content)) {
				t.Error("unexpected file size")
			}

			if len(entries) != 1 || entries[0].Name() != key {
				t.Fatal("unexpected files in storage")
			}
		})
	}
}

type failingReader struct{}

func (failingReader) Read(p []byte) (int, error) {
	return 0, errors.New("read failure")
}

func TestLocalStorage_SaveReadFailure(t *testing.T) {
	root := t.TempDir()

	storage, err := NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}

	reader := io.MultiReader(strings.NewReader("partial content"), failingReader{})

	_, err = storage.Save(context.Background(), uuid.NewString(), reader, 1024)

	if err == nil {
		t.Fatal("expected read error")
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Fatal("partial file must be removed")
	}
}

type cancelingReader struct {
	cancel context.CancelFunc
}

func (r cancelingReader) Read(p []byte) (int, error) {
	n := copy(p, "partial content")
	r.cancel()
	return n, nil
}

func TestLocalStorage_SaveCanceled(t *testing.T) {
	root := t.TempDir()

	storage, err := NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_, err = storage.Save(ctx, uuid.NewString(), cancelingReader{cancel: cancel}, 1024)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Fatal("temporary file must be removed")
	}
}

func TestLocalStorage_InvalidKey(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	keys := []string{
		"../outside.txt",
		`..\outside.txt`,
		"/outside.txt",
		"photo.jpg",
		"",
	}

	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			_, err := storage.Save(context.Background(), key, strings.NewReader("content"), 1024)

			if err == nil {
				t.Error("invalid key must be rejected")
			}

			if err := storage.Delete(context.Background(), key); err == nil {
				t.Error("invalid deletion key must be rejected")
			}
		})
	}
}

func TestLocalStorage_Open(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	key := uuid.NewString()

	const content = "document content"

	_, err = storage.Save(ctx, key, strings.NewReader(content), 1024)
	if err != nil {
		t.Fatal(err)
	}

	reader, err := storage.Open(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("unexpected content: %q", data)
	}
}

func TestLocalStorage_OpenMissingFile(t *testing.T) {
	storage, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	_, err = storage.Open(context.Background(), uuid.NewString())

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected error: %v", err)
	}
}

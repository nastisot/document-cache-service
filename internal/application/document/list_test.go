package document

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/nastisot/document-cache-service/internal/domain"
)

func TestList_OwnDocuments(t *testing.T) {
	expected := []DocumentSummary{
		{
			ID:   "document-id",
			Name: "contract.json",
		},
	}

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			if query.OwnerID != 42 || query.ViewerID != 42 {
				t.Error("unexpected owner or viewer ID")
			}

			if query.Limit != defaultListLimit {
				t.Error("unexpected default limit")
			}

			if query.Filter.Field != FilterNone {
				t.Error("unexpected filter")
			}

			return expected, nil
		},
	}

	service := NewService(repository, nil, nil, 1024, 1024)

	documents, err := service.List(
		context.Background(),
		ListInput{
			ViewerID: 42,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(documents, expected) {
		t.Error("unexpected documents")
	}
}

func TestList_OtherOwnerWithFilter(t *testing.T) {
	users := &userLookupStub{
		findFn: func(ctx context.Context, logins []string) (map[string]int64, error) {
			if !reflect.DeepEqual(logins, []string{"alice123"}) {
				t.Error("unexpected owner login")
			}

			return map[string]int64{
				"alice123": 2,
			}, nil
		},
	}

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			expected := ListQuery{
				ViewerID: 1,
				OwnerID:  2,
				Limit:    20,
				Filter: DocumentFilter{
					Field: FilterPublic,
					Value: true,
				},
			}

			if !reflect.DeepEqual(query, expected) {
				t.Errorf("unexpected query: %+v", query)
			}

			return nil, nil
		},
	}

	service := NewService(repository, users, nil, 1024, 1024)

	documents, err := service.List(
		context.Background(),
		ListInput{
			ViewerID:   1,
			OwnerLogin: "alice123",
			Key:        "public",
			Value:      "true",
			Limit:      20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if documents == nil || len(documents) != 0 {
		t.Error("expected non-nil empty list")
	}
}

func TestList_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input ListInput
	}{
		{
			name: "negative limit",
			input: ListInput{
				Limit: -1,
			},
		},
		{
			name: "limit exceeded",
			input: ListInput{
				Limit: 1001,
			},
		},
		{
			name: "missing filter value",
			input: ListInput{
				Key: "name",
			},
		},
		{
			name: "missing filter key",
			input: ListInput{
				Value: "document.txt",
			},
		},
		{
			name: "unsupported filter",
			input: ListInput{
				Key:   "password_hash",
				Value: "test",
			},
		},
		{
			name: "SQL injection in key",
			input: ListInput{
				Key:   "name OR 1=1",
				Value: "test",
			},
		},
		{
			name: "invalid boolean",
			input: ListInput{
				Key:   "public",
				Value: "maybe",
			},
		},
		{
			name: "invalid UUID",
			input: ListInput{
				Key:   "id",
				Value: "invalid",
			},
		},
		{
			name: "invalid creation date",
			input: ListInput{
				Key:   "created",
				Value: "yesterday",
			},
		},
		{
			name: "invalid owner login",
			input: ListInput{
				OwnerLogin: "abc",
			},
		},
	}

	service := NewService(nil, nil, nil, 1024, 1024)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.input.ViewerID = 1

			_, err := service.List(context.Background(), tt.input)

			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestList_OwnerNotFound(t *testing.T) {
	users := &userLookupStub{
		findFn: func(ctx context.Context, logins []string) (map[string]int64, error) {
			return map[string]int64{}, nil
		},
	}

	service := NewService(nil, users, nil, 1024, 1024)

	_, err := service.List(
		context.Background(),
		ListInput{
			ViewerID:   1,
			OwnerLogin: "unknown123",
		},
	)

	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("unexpected error: %v", err)
	}
}

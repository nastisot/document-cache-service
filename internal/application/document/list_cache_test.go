package document

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nastisot/document-cache-service/internal/infrastructure/cache"
)

func newCachedListService(t *testing.T, repository DocumentRepository) *Service {
	t.Helper()

	listCache, err := cache.NewLRU[ListCacheKey, []DocumentSummary](32, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	service := NewService(repository, nil, nil, 1024, 1024)
	service.SetCaches(Caches{
		List: listCache,
	})

	return service
}

func TestListCache_Hit(t *testing.T) {
	var calls atomic.Int32

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			calls.Add(1)

			return []DocumentSummary{
				{Name: "document.txt"},
			}, nil
		},
	}

	service := newCachedListService(t, repository)

	input := ListInput{
		ViewerID: 42,
	}

	for i := 0; i < 3; i++ {
		docs, err := service.List(context.Background(), input)
		if err != nil {
			t.Fatal(err)
		}

		if len(docs) != 1 || docs[0].Name != "document.txt" {
			t.Fatal("unexpected documents")
		}
	}

	if calls.Load() != 1 {
		t.Fatalf("repository calls = %d, want 1", calls.Load())
	}
}

func TestListCache_ViewerIsolation(t *testing.T) {
	var calls atomic.Int32

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			calls.Add(1)

			docs := []DocumentSummary{{Name: "public.txt"}}

			if query.ViewerID == query.OwnerID {
				docs = append(docs, DocumentSummary{
					Name: "private.txt",
				})
			}
			return docs, nil
		},
	}

	service := newCachedListService(t, repository)

	ownerQuery := ListQuery{
		ViewerID: 42,
		OwnerID:  42,
		Limit:    100,
	}

	guestQuery := ownerQuery
	guestQuery.ViewerID = 43

	ownerDocs, err := service.listDocuments(context.Background(), ownerQuery)
	if err != nil {
		t.Fatal(err)
	}

	guestDocs, err := service.listDocuments(context.Background(), guestQuery)
	if err != nil {
		t.Fatal(err)
	}

	if len(ownerDocs) != 2 {
		t.Fatal("unexpected owner documents")
	}

	if len(guestDocs) != 1 || guestDocs[0].Name != "public.txt" {
		t.Fatal("private documents leaked through cache")
	}

	if calls.Load() != 2 {
		t.Fatal("viewers must use different cache entries")
	}
}

func TestListCache_Invalidation(t *testing.T) {
	var calls atomic.Int32

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			calls.Add(1)
			return []DocumentSummary{}, nil
		},
	}

	service := newCachedListService(t, repository)
	ctx := context.Background()

	queries := []ListQuery{
		{ViewerID: 42, OwnerID: 42, Limit: 100},
		{ViewerID: 43, OwnerID: 42, Limit: 100},
		{ViewerID: 44, OwnerID: 44, Limit: 100},
	}

	for _, query := range queries {
		if _, err := service.listDocuments(ctx, query); err != nil {
			t.Fatal(err)
		}
	}

	if calls.Load() != 3 {
		t.Fatal("expected three initial cache misses")
	}
	service.invalidateLists(42)

	for _, query := range queries {
		if _, err := service.listDocuments(ctx, query); err != nil {
			t.Fatal(err)
		}
	}

	if calls.Load() != 5 {
		t.Fatalf("repository calls = %d, want 5", calls.Load())
	}
}

func TestListCache_ConcurrentRequests(t *testing.T) {
	const workers = 50

	var calls atomic.Int32
	var wg sync.WaitGroup

	start := make(chan struct{})
	loading := make(chan struct{})
	release := make(chan struct{})

	repository := &documentRepositoryStub{
		listFn: func(ctx context.Context, query ListQuery) ([]DocumentSummary, error) {
			if calls.Add(1) == 1 {
				close(loading)
			}

			select {
			case <-release:
			case <-ctx.Done():
				return nil, ctx.Err()
			}

			return []DocumentSummary{{Name: "document.txt"}}, nil
		},
	}

	service := newCachedListService(t, repository)

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			docs, err := service.List(context.Background(), ListInput{ViewerID: 42})
			if err != nil {
				t.Errorf("list documents: %v", err)
				return
			}

			if len(docs) != 1 {
				t.Error("unexpected documents")
			}
		}()
	}
	close(start)

	<-loading
	close(release)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("repository calls = %d, want 1", calls.Load())
	}
}

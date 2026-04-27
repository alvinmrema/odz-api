package bookmakers

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	bookmakers []Bookmaker
	total      int
	lastFilter ListFilter
	err        error
}

func (f *fakeStore) ListActive(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error) {
	_ = ctx
	f.lastFilter = filter
	return f.bookmakers, f.total, f.err
}

func TestServiceListActive(t *testing.T) {
	t.Parallel()

	store := &fakeStore{
		bookmakers: []Bookmaker{
			{ID: uuid.New(), Name: "Betway", Code: "betway", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		},
		total: 1,
	}

	service := NewService(store)
	response, err := service.ListActive(context.Background(), " bet ", 250, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(response.Bookmakers) != 1 {
		t.Fatalf("expected 1 bookmaker, got %d", len(response.Bookmakers))
	}
	if response.Bookmakers[0].Name != "Betway" {
		t.Fatalf("expected Betway, got %q", response.Bookmakers[0].Name)
	}
	if response.Pagination.Total != 1 {
		t.Fatalf("expected total 1, got %d", response.Pagination.Total)
	}
	if store.lastFilter.Query == nil || *store.lastFilter.Query != "bet" {
		t.Fatalf("expected trimmed search query")
	}
}

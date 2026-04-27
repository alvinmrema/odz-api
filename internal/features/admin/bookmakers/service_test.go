package adminbookmakers

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	bookmaker  *Bookmaker
	bookmakers []Bookmaker
	listTotal  int
	lastFilter ListFilter
	created    CreateBookmaker
	update     BookmakerUpdate
	deletedID  uuid.UUID
	auditLogs  []AuditLog
	err        error
}

func (f *fakeStore) List(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error) {
	_ = ctx
	f.lastFilter = filter
	return f.bookmakers, f.listTotal, f.err
}

func (f *fakeStore) GetByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error) {
	_ = ctx
	_ = bookmakerID
	if f.err != nil {
		return nil, f.err
	}
	if f.bookmaker == nil {
		return nil, ErrNotFound
	}
	bookmaker := *f.bookmaker
	return &bookmaker, nil
}

func (f *fakeStore) Insert(ctx context.Context, bookmaker CreateBookmaker) error {
	_ = ctx
	f.created = bookmaker
	if f.bookmaker == nil {
		f.bookmaker = &Bookmaker{
			ID:         bookmaker.ID,
			Name:       bookmaker.Name,
			Code:       bookmaker.Code,
			WebsiteURL: bookmaker.WebsiteURL,
			LogoURL:    bookmaker.LogoURL,
			IsActive:   bookmaker.IsActive,
			CreatedAt:  bookmaker.CreatedAt,
			UpdatedAt:  bookmaker.UpdatedAt,
		}
	}
	return f.err
}

func (f *fakeStore) Update(ctx context.Context, update BookmakerUpdate) error {
	_ = ctx
	f.update = update
	if f.bookmaker != nil {
		if update.SetName && update.Name != nil {
			f.bookmaker.Name = *update.Name
		}
		if update.SetCode && update.Code != nil {
			f.bookmaker.Code = *update.Code
		}
		if update.SetWebsiteURL {
			f.bookmaker.WebsiteURL = update.WebsiteURL
		}
		if update.SetLogoURL {
			f.bookmaker.LogoURL = update.LogoURL
		}
		if update.SetIsActive && update.IsActive != nil {
			f.bookmaker.IsActive = *update.IsActive
		}
		f.bookmaker.UpdatedAt = update.UpdatedAt
	}
	return f.err
}

func (f *fakeStore) Delete(ctx context.Context, bookmakerID uuid.UUID) error {
	_ = ctx
	f.deletedID = bookmakerID
	return f.err
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	_ = ctx
	f.auditLogs = append(f.auditLogs, auditLog)
	return f.err
}

func TestServiceCreateBookmaker(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	now := time.Date(2026, time.April, 5, 11, 0, 0, 0, time.UTC)
	store := &fakeStore{}

	service := NewService(store)
	service.now = func() time.Time { return now }
	service.newUUID = func() (uuid.UUID, error) { return bookmakerID, nil }

	response, err := service.Create(context.Background(), adminID, CreateBookmakerRequest{
		Name: "SportyBet",
		Code: "SportyBet",
	}, "", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.created.Code != "sportybet" {
		t.Fatalf("expected normalized code sportybet, got %q", store.created.Code)
	}
	if response.Name != "SportyBet" {
		t.Fatalf("expected bookmaker name SportyBet, got %q", response.Name)
	}
}

func TestServiceListAppliesSearchAndPagination(t *testing.T) {
	t.Parallel()

	store := &fakeStore{
		bookmakers: []Bookmaker{{ID: uuid.New(), Name: "SportyBet", Code: "sportybet", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}},
		listTotal:  1,
	}

	service := NewService(store)
	active := true
	response, err := service.List(context.Background(), " sporty ", &active, 250, 4)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.Pagination.Total != 1 {
		t.Fatalf("expected total 1, got %d", response.Pagination.Total)
	}
	if response.Pagination.Limit != maxListLimit {
		t.Fatalf("expected limit %d, got %d", maxListLimit, response.Pagination.Limit)
	}
	if store.lastFilter.Query == nil || *store.lastFilter.Query != "sporty" {
		t.Fatalf("expected trimmed query filter")
	}
}

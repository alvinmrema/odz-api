package adminusers

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	user       *User
	users      []User
	listTotal  int
	lastFilter ListFilter
	created    CreateUser
	update     UserUpdate
	deletedID  uuid.UUID
	auditLogs  []AuditLog
	err        error
}

func (f *fakeStore) List(ctx context.Context, filter ListFilter) ([]User, int, error) {
	_ = ctx
	f.lastFilter = filter
	return f.users, f.listTotal, f.err
}

func (f *fakeStore) GetByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.user == nil {
		return nil, ErrNotFound
	}
	user := *f.user
	return &user, nil
}

func (f *fakeStore) Insert(ctx context.Context, user CreateUser) error {
	_ = ctx
	f.created = user
	if f.user == nil {
		f.user = &User{
			ID:            user.ID,
			Username:      user.Username,
			Phone:         user.Phone,
			PhoneVerified: user.PhoneVerified,
			Email:         user.Email,
			EmailVerified: user.EmailVerified,
			Status:        user.Status,
			AvatarURL:     user.AvatarURL,
			CreatedAt:     user.CreatedAt,
			UpdatedAt:     user.UpdatedAt,
		}
	}
	return f.err
}

func (f *fakeStore) Update(ctx context.Context, update UserUpdate) error {
	_ = ctx
	f.update = update
	if f.user != nil {
		if update.SetUsername && update.Username != nil {
			f.user.Username = *update.Username
		}
		if update.SetPhone && update.Phone != nil {
			f.user.Phone = *update.Phone
		}
		if update.SetEmail {
			f.user.Email = update.Email
			f.user.EmailVerified = false
		}
		if update.SetAvatarURL {
			f.user.AvatarURL = update.AvatarURL
		}
		if update.SetStatus && update.Status != nil {
			f.user.Status = *update.Status
		}
		f.user.UpdatedAt = update.UpdatedAt
	}
	return f.err
}

func (f *fakeStore) Delete(ctx context.Context, userID uuid.UUID) error {
	_ = ctx
	f.deletedID = userID
	return f.err
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	_ = ctx
	f.auditLogs = append(f.auditLogs, auditLog)
	return f.err
}

func TestServiceCreateUser(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	now := time.Date(2026, time.April, 5, 11, 0, 0, 0, time.UTC)
	email := "alvin@example.com"
	store := &fakeStore{}

	service := NewService(store)
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{
		userID,
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"),
	}
	service.newUUID = func() (uuid.UUID, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}

	response, err := service.Create(context.Background(), adminID, CreateUserRequest{
		Username: "alvin",
		Phone:    "+255712345678",
		Email:    &email,
	}, "", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.created.ID != userID {
		t.Fatalf("expected created user ID %s, got %s", userID, store.created.ID)
	}
	if response.Username != "alvin" {
		t.Fatalf("expected username alvin, got %q", response.Username)
	}
}

func TestServiceUpdateUserRequiresAtLeastOneField(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeStore{})
	_, err := service.Update(context.Background(), uuid.New(), uuid.New(), UpdateUserRequest{}, "", "")
	if err != ErrNoFieldsToUpdate {
		t.Fatalf("expected ErrNoFieldsToUpdate, got %v", err)
	}
}

func TestServiceDeleteUserRecordsAudit(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		user: &User{
			ID:       userID,
			Username: "alvin",
			Phone:    "+255712345678",
			Status:   StatusActive,
		},
	}

	service := NewService(store)
	service.newUUID = func() (uuid.UUID, error) {
		return uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"), nil
	}

	if err := service.Delete(context.Background(), adminID, userID, "", ""); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.deletedID != userID {
		t.Fatalf("expected deleted user ID %s, got %s", userID, store.deletedID)
	}
	if len(store.auditLogs) != 1 {
		t.Fatalf("expected 1 audit log, got %d", len(store.auditLogs))
	}
}

func TestServiceListAppliesSearchAndPagination(t *testing.T) {
	t.Parallel()

	store := &fakeStore{
		users: []User{
			{ID: uuid.New(), Username: "alvin", Phone: "+255712345678", Status: StatusActive, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		},
		listTotal: 1,
	}

	service := NewService(store)
	response, err := service.List(context.Background(), "  alv  ", "active", 250, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.Pagination.Total != 1 {
		t.Fatalf("expected total 1, got %d", response.Pagination.Total)
	}
	if response.Pagination.Limit != maxListLimit {
		t.Fatalf("expected limit %d, got %d", maxListLimit, response.Pagination.Limit)
	}
	if response.Pagination.Offset != 5 {
		t.Fatalf("expected offset 5, got %d", response.Pagination.Offset)
	}
	if store.lastFilter.Query == nil || *store.lastFilter.Query != "alv" {
		t.Fatalf("expected trimmed query filter to be set")
	}
	if store.lastFilter.Status == nil || *store.lastFilter.Status != StatusActive {
		t.Fatalf("expected active status filter to be set")
	}
}

package users

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	getByIDUser *User
	getByIDErr  error
	update      ProfileUpdate
	updateErr   error
}

func (f *fakeStore) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	_ = ctx
	_ = id
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	if f.getByIDUser == nil {
		return nil, ErrNotFound
	}
	user := *f.getByIDUser
	return &user, nil
}

func (f *fakeStore) UpdateProfile(ctx context.Context, update ProfileUpdate) error {
	_ = ctx
	f.update = update
	return f.updateErr
}

func TestServiceGetMe(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	email := "alvin@example.com"
	store := &fakeStore{
		getByIDUser: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Email:         &email,
			EmailVerified: true,
			Status:        StatusActive,
		},
	}

	service := NewService(store)

	response, err := service.GetMe(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.ID != userID.String() {
		t.Fatalf("expected ID %s, got %s", userID, response.ID)
	}
	if response.Email == nil || *response.Email != email {
		t.Fatalf("expected email %q, got %#v", email, response.Email)
	}
}

func TestServiceUpdateMeRequiresAtLeastOneField(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeStore{})

	_, err := service.UpdateMe(context.Background(), uuid.New(), UpdateMeRequest{})
	if !errors.Is(err, ErrNoFieldsToUpdate) {
		t.Fatalf("expected ErrNoFieldsToUpdate, got %v", err)
	}
}

func TestServiceUpdateMeUpdatesAndReturnsProfile(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	now := time.Date(2026, time.March, 30, 12, 0, 0, 0, time.UTC)
	email := "alvin@example.com"
	avatarURL := "https://example.com/avatar.png"
	store := &fakeStore{
		getByIDUser: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Email:         &email,
			EmailVerified: false,
			Status:        StatusActive,
			AvatarURL:     &avatarURL,
		},
	}

	service := NewService(store)
	service.now = func() time.Time { return now }

	newUsername := "alvinm"
	response, err := service.UpdateMe(context.Background(), userID, UpdateMeRequest{
		Username: &newUsername,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if store.update.UserID != userID {
		t.Fatalf("expected update for user %s, got %s", userID, store.update.UserID)
	}
	if store.update.Username == nil || *store.update.Username != newUsername {
		t.Fatalf("expected username update %q, got %#v", newUsername, store.update.Username)
	}
	if !store.update.UpdatedAt.Equal(now) {
		t.Fatalf("expected updated_at %s, got %s", now, store.update.UpdatedAt)
	}
	if response.Username != "alvin" {
		t.Fatalf("expected response to come from stored user snapshot, got %q", response.Username)
	}
}

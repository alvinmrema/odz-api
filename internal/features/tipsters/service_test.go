package tipsters

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	profile        *Profile
	publicProfile  *Profile
	publicList     []Profile
	total          int
	performance    *PerformanceSummary
	earningSummary *EarningSummary
	earnings       []EarningEntry
	payouts        []Payout
	err            error
	update         ProfileUpdate
	statusUpdate   StatusUpdate
}

func (f *fakeStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.profile == nil {
		return nil, ErrNotFound
	}
	return f.profile, nil
}

func (f *fakeStore) GetPublicByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.publicProfile == nil {
		return nil, ErrNotFound
	}
	return f.publicProfile, nil
}

func (f *fakeStore) ListPublic(ctx context.Context, filter PublicListFilter) ([]Profile, int, error) {
	_ = ctx
	_ = filter
	if f.err != nil {
		return nil, 0, f.err
	}
	return f.publicList, f.total, nil
}

func (f *fakeStore) GetPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*PerformanceSummary, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.performance == nil {
		return &PerformanceSummary{}, nil
	}
	return f.performance, nil
}

func (f *fakeStore) GetEarningSummaryByUserID(ctx context.Context, userID uuid.UUID) (*EarningSummary, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.earningSummary == nil {
		return &EarningSummary{TipsterUserID: userID}, nil
	}
	return f.earningSummary, nil
}

func (f *fakeStore) ListEarningsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]EarningEntry, int, error) {
	_ = ctx
	_ = userID
	_ = limit
	_ = offset
	if f.err != nil {
		return nil, 0, f.err
	}
	return f.earnings, len(f.earnings), nil
}

func (f *fakeStore) ListPayoutsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Payout, int, error) {
	_ = ctx
	_ = userID
	_ = limit
	_ = offset
	if f.err != nil {
		return nil, 0, f.err
	}
	return f.payouts, len(f.payouts), nil
}

func (f *fakeStore) UpdateProfile(ctx context.Context, update ProfileUpdate) error {
	_ = ctx
	if f.err != nil {
		return f.err
	}
	f.update = update
	if f.profile != nil {
		if update.SetDisplayName && update.DisplayName != nil {
			f.profile.DisplayName = *update.DisplayName
		}
		if update.SetBio {
			f.profile.Bio = update.Bio
		}
		if update.SetCategorySlug {
			f.profile.CategorySlug = update.CategorySlug
		}
		f.profile.UpdatedAt = update.UpdatedAt
	}
	return nil
}

func (f *fakeStore) UpdateStatus(ctx context.Context, update StatusUpdate) error {
	_ = ctx
	if f.err != nil {
		return f.err
	}
	f.statusUpdate = update
	if f.profile != nil {
		f.profile.Status = update.Status
		f.profile.UpdatedAt = update.UpdatedAt
		if update.ActivatedAt != nil {
			f.profile.ActivatedAt = update.ActivatedAt
		}
	}
	return nil
}

func TestServiceRequireActiveTipster(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	service := NewService(&fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Status:        StatusActive,
			EmailVerified: true,
		},
		performance: &PerformanceSummary{
			PublishedBetslips: 5,
			WonBetslips:       3,
			LostBetslips:      2,
			BetslipWinRate:    60,
		},
	})

	profile, err := service.RequireActiveTipster(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if profile.UserID != userID {
		t.Fatalf("expected user ID %s, got %s", userID, profile.UserID)
	}
}

func TestServiceListPublic(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		publicList: []Profile{
			{
				UserID:       userID,
				DisplayName:  "Alvin Pro",
				Status:       StatusActive,
				Verified:     true,
				CategorySlug: ptr("football"),
			},
		},
		total: 1,
		performance: &PerformanceSummary{
			PublishedBetslips: 10,
			WonBetslips:       7,
			LostBetslips:      3,
		},
	}

	service := NewService(store)
	response, err := service.ListPublic(context.Background(), PublicListQuery{CategorySlug: "football"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(response.Tipsters) != 1 {
		t.Fatalf("expected 1 tipster, got %d", len(response.Tipsters))
	}
	if response.Tipsters[0].DisplayName != "Alvin Pro" {
		t.Fatalf("expected Alvin Pro, got %q", response.Tipsters[0].DisplayName)
	}
	if response.Tipsters[0].Performance.PublishedBetslips != 10 {
		t.Fatalf("expected published betslips 10, got %d", response.Tipsters[0].Performance.PublishedBetslips)
	}
}

func TestServiceGetPublicByUserID(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		publicProfile: &Profile{
			UserID:      userID,
			DisplayName: "Alvin Pro",
			Status:      StatusActive,
			Verified:    true,
		},
		performance: &PerformanceSummary{
			SettledBetslips: 8,
			WonBetslips:     5,
		},
	}

	service := NewService(store)
	response, err := service.GetPublicByUserID(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.UserID != userID.String() {
		t.Fatalf("expected user ID %s, got %s", userID, response.UserID)
	}
	if response.Performance.SettledBetslips != 8 {
		t.Fatalf("expected settled betslips 8, got %d", response.Performance.SettledBetslips)
	}
}

func TestServiceRequireActiveTipsterRejectsUnverifiedEmail(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeStore{
		profile: &Profile{
			Status:        StatusActive,
			EmailVerified: false,
		},
	})

	_, err := service.RequireActiveTipster(context.Background(), uuid.New())
	if !errors.Is(err, ErrEmailNotVerified) {
		t.Fatalf("expected ErrEmailNotVerified, got %v", err)
	}
}

func TestServiceUpdateMeUpdatesEditableFields(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	now := time.Date(2026, time.April, 3, 10, 0, 0, 0, time.UTC)
	bio := "Old bio"
	category := "football"
	store := &fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Bio:           &bio,
			CategorySlug:  &category,
			Status:        StatusActive,
			EmailVerified: true,
		},
	}

	service := NewService(store)
	service.now = func() time.Time { return now }

	displayName := "  Alvin Premium  "
	updatedBio := "  New bio  "
	clearCategory := ""

	response, err := service.UpdateMe(context.Background(), userID, UpdateMeRequest{
		DisplayName:  &displayName,
		Bio:          &updatedBio,
		CategorySlug: &clearCategory,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.update.DisplayName == nil || *store.update.DisplayName != "Alvin Premium" {
		t.Fatalf("expected trimmed display name, got %#v", store.update.DisplayName)
	}
	if store.update.Bio == nil || *store.update.Bio != "New bio" {
		t.Fatalf("expected trimmed bio, got %#v", store.update.Bio)
	}
	if !store.update.SetCategorySlug || store.update.CategorySlug != nil {
		t.Fatalf("expected category slug to be cleared, got %#v", store.update.CategorySlug)
	}
	if response.DisplayName != "Alvin Premium" {
		t.Fatalf("expected updated display name in response, got %q", response.DisplayName)
	}
	if response.CategorySlug != nil {
		t.Fatalf("expected cleared category slug in response, got %#v", response.CategorySlug)
	}
	if response.Performance.PublishedBetslips != 0 {
		t.Fatalf("expected zero-value performance when none is configured, got %#v", response.Performance)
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

func TestServiceStepDownRevokesActiveTipster(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	now := time.Date(2026, time.April, 5, 10, 0, 0, 0, time.UTC)
	store := &fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Status:        StatusActive,
			EmailVerified: true,
		},
	}

	service := NewService(store)
	service.now = func() time.Time { return now }

	response, err := service.StepDown(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.statusUpdate.Status != StatusRevoked {
		t.Fatalf("expected revoked status update, got %q", store.statusUpdate.Status)
	}
	if response.Status != string(StatusRevoked) {
		t.Fatalf("expected revoked response status, got %q", response.Status)
	}
}

func ptr(value string) *string {
	return &value
}

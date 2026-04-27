package admintipsters

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	user           *User
	profile        *TipsterProfile
	profiles       []TipsterProfile
	performance    *PerformanceSummary
	earningSummary *EarningSummary
	earnings       []EarningEntry
	payouts        []Payout
	payout         *Payout
	listTotal      int
	lastFilter     ListFilter
	inserted       CreateProfile
	statusUpdate   StatusUpdate
	auditLogs      []AuditLog
	err            error
}

func (f *fakeStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.user == nil {
		return nil, ErrUserNotFound
	}
	user := *f.user
	return &user, nil
}

func (f *fakeStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error) {
	_ = ctx
	_ = userID
	if f.err != nil {
		return nil, f.err
	}
	if f.profile == nil {
		return nil, ErrNotFound
	}
	profile := *f.profile
	return &profile, nil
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
	performance := *f.performance
	return &performance, nil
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
	summary := *f.earningSummary
	return &summary, nil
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

func (f *fakeStore) CreatePayout(ctx context.Context, payout CreatePayout) (*Payout, error) {
	_ = ctx
	if f.err != nil {
		return nil, f.err
	}
	created := Payout{
		ID:               payout.ID,
		TipsterUserID:    payout.TipsterUserID,
		Amount:           1000,
		Currency:         "TZS",
		Status:           "pending",
		EarningCount:     1,
		CreatedByAdminID: &payout.CreatedByAdminID,
		CreatedAt:        payout.CreatedAt,
		UpdatedAt:        payout.UpdatedAt,
	}
	f.payout = &created
	return &created, nil
}

func (f *fakeStore) GetPayoutByID(ctx context.Context, payoutID uuid.UUID) (*Payout, error) {
	_ = ctx
	_ = payoutID
	if f.err != nil {
		return nil, f.err
	}
	if f.payout == nil {
		return nil, ErrPayoutNotFound
	}
	payout := *f.payout
	return &payout, nil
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

func (f *fakeStore) MarkPayoutPaid(ctx context.Context, payoutID, adminID uuid.UUID, paidAt time.Time) (*Payout, error) {
	_ = ctx
	_ = payoutID
	if f.err != nil {
		return nil, f.err
	}
	if f.payout == nil {
		return nil, ErrPayoutNotFound
	}
	f.payout.Status = "paid"
	f.payout.PaidByAdminID = &adminID
	f.payout.PaidAt = &paidAt
	f.payout.UpdatedAt = paidAt
	payout := *f.payout
	return &payout, nil
}

func (f *fakeStore) CancelPayout(ctx context.Context, payoutID uuid.UUID, cancelledAt time.Time) (*Payout, error) {
	_ = ctx
	_ = payoutID
	if f.err != nil {
		return nil, f.err
	}
	if f.payout == nil {
		return nil, ErrPayoutNotFound
	}
	f.payout.Status = "cancelled"
	f.payout.UpdatedAt = cancelledAt
	payout := *f.payout
	return &payout, nil
}

func (f *fakeStore) List(ctx context.Context, filter ListFilter) ([]TipsterProfile, int, error) {
	_ = ctx
	f.lastFilter = filter
	if f.err != nil {
		return nil, 0, f.err
	}
	return f.profiles, f.listTotal, nil
}

func (f *fakeStore) Insert(ctx context.Context, profile CreateProfile) error {
	_ = ctx
	f.inserted = profile
	if f.profile == nil {
		f.profile = &TipsterProfile{
			UserID:       profile.UserID,
			DisplayName:  profile.DisplayName,
			Bio:          profile.Bio,
			CategorySlug: profile.CategorySlug,
			Verified:     profile.Verified,
			Status:       profile.Status,
			IssuedAt:     profile.IssuedAt,
			ActivatedAt:  profile.ActivatedAt,
			CreatedAt:    profile.CreatedAt,
			UpdatedAt:    profile.UpdatedAt,
			User:         *f.user,
		}
	}
	return f.err
}

func (f *fakeStore) UpdateStatus(ctx context.Context, update StatusUpdate) error {
	_ = ctx
	f.statusUpdate = update
	if f.profile != nil {
		f.profile.Status = update.Status
		if update.ActivatedAt != nil {
			f.profile.ActivatedAt = update.ActivatedAt
		}
		f.profile.UpdatedAt = update.UpdatedAt
	}
	return f.err
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	_ = ctx
	f.auditLogs = append(f.auditLogs, auditLog)
	return f.err
}

func TestServiceCreateIssuesTipsterProfile(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	now := time.Date(2026, time.April, 5, 10, 0, 0, 0, time.UTC)
	email := "tipster@example.com"
	store := &fakeStore{
		user: &User{
			ID:            userID,
			Username:      "tipster_candidate",
			Phone:         "+255712345678",
			Email:         &email,
			EmailVerified: false,
			Status:        UserStatusActive,
		},
	}

	service := NewService(store)
	service.now = func() time.Time { return now }
	ids := []uuid.UUID{
		uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"),
	}
	service.newUUID = func() (uuid.UUID, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}

	response, err := service.Create(context.Background(), adminID, CreateTipsterRequest{
		UserID:      userID.String(),
		DisplayName: "Tipster Prime",
	}, "Mozilla/5.0", "127.0.0.1:12345")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.inserted.Status != TipsterStatusIssued {
		t.Fatalf("expected issued status, got %q", store.inserted.Status)
	}
	if response.DisplayName != "Tipster Prime" {
		t.Fatalf("expected display name Tipster Prime, got %q", response.DisplayName)
	}
	if len(store.auditLogs) != 1 {
		t.Fatalf("expected 1 audit log, got %d", len(store.auditLogs))
	}
}

func TestServiceUpdateStatusRequiresVerifiedEmailForActivation(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	email := "tipster@example.com"
	store := &fakeStore{
		profile: &TipsterProfile{
			UserID:      userID,
			DisplayName: "Tipster Prime",
			Status:      TipsterStatusIssued,
			User: User{
				ID:            userID,
				Username:      "tipster_candidate",
				Phone:         "+255712345678",
				Email:         &email,
				EmailVerified: false,
				Status:        UserStatusActive,
			},
		},
	}

	service := NewService(store)
	_, err := service.UpdateStatus(context.Background(), uuid.New(), userID, UpdateTipsterStatusRequest{
		Status: TipsterStatusActive,
	}, "", "")
	if err != ErrEmailNotVerified {
		t.Fatalf("expected ErrEmailNotVerified, got %v", err)
	}
}

func TestServiceRevokeChangesStatusAndRecordsAudit(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		profile: &TipsterProfile{
			UserID:      userID,
			DisplayName: "Tipster Prime",
			Status:      TipsterStatusActive,
			User: User{
				ID:            userID,
				Username:      "tipster_candidate",
				Phone:         "+255712345678",
				EmailVerified: true,
				Status:        UserStatusActive,
			},
		},
	}

	service := NewService(store)
	service.newUUID = func() (uuid.UUID, error) {
		return uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3"), nil
	}

	response, err := service.Revoke(context.Background(), adminID, userID, "", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.statusUpdate.Status != TipsterStatusRevoked {
		t.Fatalf("expected revoked status update, got %q", store.statusUpdate.Status)
	}
	if response.Status != string(TipsterStatusRevoked) {
		t.Fatalf("expected revoked response, got %q", response.Status)
	}
	if len(store.auditLogs) != 1 {
		t.Fatalf("expected 1 audit log, got %d", len(store.auditLogs))
	}
}

func TestServiceListAppliesSearchAndPagination(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		profiles: []TipsterProfile{
			{
				UserID:      userID,
				DisplayName: "Tipster Prime",
				Status:      TipsterStatusIssued,
				User: User{
					ID:       userID,
					Username: "tipster_candidate",
					Phone:    "+255712345678",
					Status:   UserStatusActive,
				},
			},
		},
		listTotal: 1,
	}

	service := NewService(store)
	response, err := service.List(context.Background(), "  prime  ", "issued", 500, 3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.Pagination.Total != 1 {
		t.Fatalf("expected total 1, got %d", response.Pagination.Total)
	}
	if response.Pagination.Limit != maxListLimit {
		t.Fatalf("expected limit %d, got %d", maxListLimit, response.Pagination.Limit)
	}
	if response.Pagination.Offset != 3 {
		t.Fatalf("expected offset 3, got %d", response.Pagination.Offset)
	}
	if store.lastFilter.Query == nil || *store.lastFilter.Query != "prime" {
		t.Fatalf("expected trimmed query filter to be set")
	}
	if store.lastFilter.Status == nil || *store.lastFilter.Status != TipsterStatusIssued {
		t.Fatalf("expected issued status filter to be set")
	}
}

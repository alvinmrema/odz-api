package betslips

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	bookmaker                 *Bookmaker
	betslip                   *Betslip
	publicBetslip             *Betslip
	publicBetslips            []Betslip
	legs                      []Leg
	publicLegsByBetslip       map[uuid.UUID][]Leg
	publicTipstersByBetslip   map[uuid.UUID]DiscoveryTipster
	publicBookmakersByBetslip map[uuid.UUID]DiscoveryBookmaker
	publicPerformanceByUserID map[uuid.UUID]TipsterPerformance
	legsCount                 int
	listTotal                 int
	inserted                  CreateBetslip
	updated                   BetslipUpdate
	published                 PublishUpdate
	deletedBetslipID          uuid.UUID
	insertedLeg               CreateLeg
	updatedLeg                LegUpdate
	deletedLegID              uuid.UUID
	purchased                 bool
	err                       error
	legErr                    error
	bookmakerErr              error
}

func (f *fakeStore) GetBookmakerByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error) {
	_ = ctx
	_ = bookmakerID
	if f.bookmakerErr != nil {
		return nil, f.bookmakerErr
	}
	if f.bookmaker == nil {
		return nil, ErrBookmakerNotFound
	}
	bookmaker := *f.bookmaker
	return &bookmaker, nil
}

func (f *fakeStore) GetTipsterPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*TipsterPerformance, error) {
	_ = ctx
	if f.err != nil {
		return nil, f.err
	}
	performance, ok := f.publicPerformanceByUserID[userID]
	if !ok {
		return &TipsterPerformance{}, nil
	}
	return &performance, nil
}

func (f *fakeStore) InsertBetslip(ctx context.Context, betslip CreateBetslip) error {
	_ = ctx
	f.inserted = betslip
	if f.betslip == nil {
		f.betslip = &Betslip{
			ID:            betslip.ID,
			TipsterUserID: betslip.TipsterUserID,
			BookmakerID:   betslip.BookmakerID,
			Title:         betslip.Title,
			Description:   betslip.Description,
			TotalOdds:     betslip.TotalOdds,
			StakePrice:    betslip.StakePrice,
			RiskLevel:     betslip.RiskLevel,
			Sport:         betslip.Sport,
			Status:        betslip.Status,
			ExpiresAt:     betslip.ExpiresAt,
			PublishedAt:   betslip.PublishedAt,
			CreatedAt:     betslip.CreatedAt,
			UpdatedAt:     betslip.UpdatedAt,
		}
	}
	return f.err
}

func (f *fakeStore) GetBetslipByIDForTipster(ctx context.Context, betslipID, tipsterUserID uuid.UUID) (*Betslip, error) {
	_ = ctx
	_ = betslipID
	_ = tipsterUserID
	if f.err != nil {
		return nil, f.err
	}
	if f.betslip == nil {
		return nil, ErrNotFound
	}
	betslip := *f.betslip
	return &betslip, nil
}

func (f *fakeStore) GetPublishedBetslipByID(ctx context.Context, betslipID uuid.UUID) (*Betslip, *DiscoveryTipster, *DiscoveryBookmaker, error) {
	_ = ctx
	_ = betslipID
	if f.err != nil {
		return nil, nil, nil, f.err
	}
	if f.publicBetslip == nil {
		return nil, nil, nil, ErrNotFound
	}
	betslip := *f.publicBetslip
	tipster := f.publicTipstersByBetslip[betslip.ID]
	bookmaker := f.publicBookmakersByBetslip[betslip.ID]
	return &betslip, &tipster, &bookmaker, nil
}

func (f *fakeStore) HasSuccessfulPurchase(ctx context.Context, userID, betslipID uuid.UUID) (bool, error) {
	_ = ctx
	_ = userID
	_ = betslipID
	if f.err != nil {
		return false, f.err
	}
	return f.purchased, nil
}

func (f *fakeStore) ListPublishedBetslips(ctx context.Context, filter DiscoveryFilter) ([]Betslip, map[uuid.UUID][]Leg, map[uuid.UUID]DiscoveryTipster, map[uuid.UUID]DiscoveryBookmaker, int, error) {
	_ = ctx
	_ = filter
	if f.err != nil {
		return nil, nil, nil, nil, 0, f.err
	}
	return f.publicBetslips, f.publicLegsByBetslip, f.publicTipstersByBetslip, f.publicBookmakersByBetslip, f.listTotal, nil
}

func (f *fakeStore) DeleteDraftBetslip(ctx context.Context, betslipID, tipsterUserID uuid.UUID) error {
	_ = ctx
	_ = tipsterUserID
	if f.err != nil {
		return f.err
	}
	f.deletedBetslipID = betslipID
	f.betslip = nil
	return nil
}

func (f *fakeStore) UpdateBetslipDraft(ctx context.Context, update BetslipUpdate) error {
	_ = ctx
	f.updated = update
	if f.err != nil {
		return f.err
	}
	if f.betslip != nil {
		if update.SetBookmakerID && update.BookmakerID != nil {
			f.betslip.BookmakerID = *update.BookmakerID
		}
		if update.SetTitle && update.Title != nil {
			f.betslip.Title = *update.Title
		}
		if update.SetDescription {
			f.betslip.Description = update.Description
		}
		if update.SetTotalOdds && update.TotalOdds != nil {
			f.betslip.TotalOdds = *update.TotalOdds
		}
		if update.SetStakePrice && update.StakePrice != nil {
			f.betslip.StakePrice = *update.StakePrice
		}
		if update.SetRiskLevel && update.RiskLevel != nil {
			f.betslip.RiskLevel = *update.RiskLevel
		}
		if update.SetSport && update.Sport != nil {
			f.betslip.Sport = *update.Sport
		}
		if update.SetExpiresAt && update.ExpiresAt != nil {
			f.betslip.ExpiresAt = *update.ExpiresAt
		}
		f.betslip.UpdatedAt = update.UpdatedAt
	}
	return nil
}

func (f *fakeStore) PublishBetslip(ctx context.Context, update PublishUpdate) error {
	_ = ctx
	f.published = update
	if f.err != nil {
		return f.err
	}
	if f.betslip != nil {
		f.betslip.Status = update.Status
		publishedAt := update.PublishedAt
		f.betslip.PublishedAt = &publishedAt
		f.betslip.UpdatedAt = update.UpdatedAt
	}
	return nil
}

func (f *fakeStore) ListLegs(ctx context.Context, betslipID uuid.UUID) ([]Leg, error) {
	_ = ctx
	_ = betslipID
	if f.legErr != nil {
		return nil, f.legErr
	}
	return f.legs, nil
}

func (f *fakeStore) CountLegs(ctx context.Context, betslipID uuid.UUID) (int, error) {
	_ = ctx
	_ = betslipID
	if f.legErr != nil {
		return 0, f.legErr
	}
	return f.legsCount, nil
}

func (f *fakeStore) InsertLeg(ctx context.Context, leg CreateLeg) error {
	_ = ctx
	f.insertedLeg = leg
	if f.legErr != nil {
		return f.legErr
	}
	f.legs = append(f.legs, Leg{
		ID:            leg.ID,
		BetslipID:     leg.BetslipID,
		Position:      leg.Position,
		EventName:     leg.EventName,
		MarketType:    leg.MarketType,
		Selection:     leg.Selection,
		Odds:          leg.Odds,
		EventStartsAt: leg.EventStartsAt,
		CreatedAt:     leg.CreatedAt,
	})
	return nil
}

func (f *fakeStore) GetLegByID(ctx context.Context, legID, betslipID uuid.UUID) (*Leg, error) {
	_ = ctx
	_ = betslipID
	if f.legErr != nil {
		return nil, f.legErr
	}
	for _, leg := range f.legs {
		if leg.ID == legID {
			copy := leg
			return &copy, nil
		}
	}
	return nil, ErrLegNotFound
}

func (f *fakeStore) UpdateLeg(ctx context.Context, update LegUpdate) error {
	_ = ctx
	f.updatedLeg = update
	if f.legErr != nil {
		return f.legErr
	}
	for idx := range f.legs {
		if f.legs[idx].ID == update.ID {
			if update.SetPosition && update.Position != nil {
				f.legs[idx].Position = *update.Position
			}
			if update.SetEventName && update.EventName != nil {
				f.legs[idx].EventName = *update.EventName
			}
			if update.SetMarketType && update.MarketType != nil {
				f.legs[idx].MarketType = *update.MarketType
			}
			if update.SetSelection && update.Selection != nil {
				f.legs[idx].Selection = *update.Selection
			}
			if update.SetOdds && update.Odds != nil {
				f.legs[idx].Odds = *update.Odds
			}
			if update.SetEventStartsAt {
				f.legs[idx].EventStartsAt = update.EventStartsAt
			}
			return nil
		}
	}
	return ErrLegNotFound
}

func (f *fakeStore) DeleteLeg(ctx context.Context, legID, betslipID uuid.UUID) error {
	_ = ctx
	_ = betslipID
	if f.legErr != nil {
		return f.legErr
	}
	f.deletedLegID = legID
	next := make([]Leg, 0, len(f.legs))
	for _, leg := range f.legs {
		if leg.ID != legID {
			next = append(next, leg)
		}
	}
	f.legs = next
	return nil
}

func TestServiceCreateDraftBetslip(t *testing.T) {
	t.Parallel()

	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	now := time.Date(2026, time.April, 5, 11, 0, 0, 0, time.UTC)
	store := &fakeStore{
		bookmaker: &Bookmaker{ID: bookmakerID, Name: "Betway", Code: "betway", IsActive: true},
	}

	service := NewService(store)
	service.now = func() time.Time { return now }
	service.newUUID = func() (uuid.UUID, error) { return betslipID, nil }

	response, err := service.Create(context.Background(), tipsterID, CreateBetslipRequest{
		BookmakerID: bookmakerID.String(),
		Title:       "Weekend Acca",
		TotalOdds:   4.35,
		StakePrice:  2000,
		RiskLevel:   RiskMedium,
		Sport:       "football",
		ExpiresAt:   now.Add(2 * time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.inserted.Status != StatusDraft {
		t.Fatalf("expected draft status, got %q", store.inserted.Status)
	}
	if response.Title != "Weekend Acca" {
		t.Fatalf("expected title Weekend Acca, got %q", response.Title)
	}
}

func TestServicePublishRequiresLegs(t *testing.T) {
	t.Parallel()

	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		bookmaker: &Bookmaker{ID: bookmakerID, Name: "Betway", Code: "betway", IsActive: true},
		betslip: &Betslip{
			ID:            uuid.New(),
			TipsterUserID: tipsterID,
			BookmakerID:   bookmakerID,
			Title:         "Weekend Acca",
			TotalOdds:     4.35,
			StakePrice:    2000,
			RiskLevel:     RiskMedium,
			Sport:         "football",
			Status:        StatusDraft,
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		},
		legsCount: 0,
	}

	service := NewService(store)
	_, err := service.Publish(context.Background(), tipsterID, store.betslip.ID)
	if err != ErrCannotPublishWithoutLegs {
		t.Fatalf("expected ErrCannotPublishWithoutLegs, got %v", err)
	}
}

func TestServiceAddLegToDraft(t *testing.T) {
	t.Parallel()

	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	legID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	store := &fakeStore{
		betslip: &Betslip{
			ID:            betslipID,
			TipsterUserID: tipsterID,
			BookmakerID:   uuid.New(),
			Title:         "Weekend Acca",
			TotalOdds:     4.35,
			StakePrice:    2000,
			RiskLevel:     RiskMedium,
			Sport:         "football",
			Status:        StatusDraft,
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		},
	}

	service := NewService(store)
	service.newUUID = func() (uuid.UUID, error) { return legID, nil }

	response, err := service.AddLeg(context.Background(), tipsterID, betslipID, CreateLegRequest{
		Position:   1,
		EventName:  "Arsenal vs Chelsea",
		MarketType: "match_winner",
		Selection:  "Arsenal",
		Odds:       1.85,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.insertedLeg.ID != legID {
		t.Fatalf("expected inserted leg ID %s, got %s", legID, store.insertedLeg.ID)
	}
	if len(response.Legs) != 1 {
		t.Fatalf("expected 1 leg in response, got %d", len(response.Legs))
	}
}

func TestServiceDeleteDraftBetslip(t *testing.T) {
	t.Parallel()

	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		betslip: &Betslip{
			ID:            betslipID,
			TipsterUserID: tipsterID,
			BookmakerID:   uuid.New(),
			Title:         "Weekend Acca",
			TotalOdds:     4.35,
			StakePrice:    2000,
			RiskLevel:     RiskMedium,
			Sport:         "football",
			Status:        StatusDraft,
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		},
	}

	service := NewService(store)
	if err := service.Delete(context.Background(), tipsterID, betslipID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if store.deletedBetslipID != betslipID {
		t.Fatalf("expected deleted betslip ID %s, got %s", betslipID, store.deletedBetslipID)
	}
}

func TestServiceListPublishedBetslips(t *testing.T) {
	t.Parallel()

	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		publicBetslips: []Betslip{
			{
				ID:            betslipID,
				TipsterUserID: tipsterID,
				BookmakerID:   bookmakerID,
				Title:         "Weekend Acca",
				TotalOdds:     4.35,
				StakePrice:    2000,
				RiskLevel:     RiskMedium,
				Sport:         "football",
				Status:        StatusPublished,
				ExpiresAt:     time.Now().UTC().Add(time.Hour),
				CreatedAt:     time.Now().UTC(),
			},
		},
		publicLegsByBetslip: map[uuid.UUID][]Leg{
			betslipID: {
				{ID: uuid.New(), BetslipID: betslipID, Position: 1, EventName: "A vs B", MarketType: "match_winner", Selection: "A", Odds: 1.85, CreatedAt: time.Now().UTC()},
			},
		},
		publicTipstersByBetslip: map[uuid.UUID]DiscoveryTipster{
			betslipID: {UserID: tipsterID, DisplayName: "Tipster Prime"},
		},
		publicBookmakersByBetslip: map[uuid.UUID]DiscoveryBookmaker{
			betslipID: {ID: bookmakerID, Name: "Betway", Code: "betway"},
		},
		publicPerformanceByUserID: map[uuid.UUID]TipsterPerformance{
			tipsterID: {PublishedBetslips: 12, WonBetslips: 7, LostBetslips: 5, BetslipWinRate: 58.33},
		},
		listTotal: 1,
	}

	service := NewService(store)
	response, err := service.ListPublished(context.Background(), DiscoveryQuery{Sport: "football"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(response.Betslips) != 1 {
		t.Fatalf("expected 1 published betslip, got %d", len(response.Betslips))
	}
	if response.Betslips[0].Tipster.DisplayName != "Tipster Prime" {
		t.Fatalf("expected tipster display name Tipster Prime, got %q", response.Betslips[0].Tipster.DisplayName)
	}
	if response.Betslips[0].Tipster.Performance.PublishedBetslips != 12 {
		t.Fatalf("expected published betslips 12, got %d", response.Betslips[0].Tipster.Performance.PublishedBetslips)
	}
	if len(response.Betslips[0].Legs) != 0 {
		t.Fatalf("expected discovery list to keep legs locked, got %d", len(response.Betslips[0].Legs))
	}
	if !response.Betslips[0].IsLocked {
		t.Fatalf("expected discovery list betslip to be locked")
	}
}

func TestServiceGetPublishedByIDLocksNonExpiredUnpurchasedBetslip(t *testing.T) {
	t.Parallel()

	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78e2")
	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78e3")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78e4")
	description := "Locked until purchased"
	store := &fakeStore{
		publicBetslip: &Betslip{
			ID:            betslipID,
			TipsterUserID: tipsterID,
			BookmakerID:   bookmakerID,
			Title:         "Weekend Acca",
			Description:   &description,
			TotalOdds:     4.35,
			StakePrice:    2000,
			RiskLevel:     RiskMedium,
			Sport:         "football",
			Status:        StatusPublished,
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
			CreatedAt:     time.Now().UTC(),
		},
		legs: []Leg{
			{ID: uuid.New(), BetslipID: betslipID, Position: 1, EventName: "A vs B", MarketType: "match_winner", Selection: "A", Odds: 1.85, CreatedAt: time.Now().UTC()},
		},
		publicTipstersByBetslip: map[uuid.UUID]DiscoveryTipster{
			betslipID: {UserID: tipsterID, DisplayName: "Tipster Prime"},
		},
		publicBookmakersByBetslip: map[uuid.UUID]DiscoveryBookmaker{
			betslipID: {ID: bookmakerID, Name: "Betway", Code: "betway"},
		},
	}

	service := NewService(store)
	response, err := service.GetPublishedByID(context.Background(), betslipID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !response.IsLocked {
		t.Fatalf("expected betslip to be locked")
	}
	if response.Description != nil {
		t.Fatalf("expected description to be hidden")
	}
	if len(response.Legs) != 0 {
		t.Fatalf("expected legs to be hidden, got %d", len(response.Legs))
	}
}

func TestServiceGetPublishedByIDUnlocksPurchasedBetslip(t *testing.T) {
	t.Parallel()

	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78f2")
	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78f3")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78f4")
	viewerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78f5")
	description := "Unlocked"
	store := &fakeStore{
		publicBetslip: &Betslip{
			ID:            betslipID,
			TipsterUserID: tipsterID,
			BookmakerID:   bookmakerID,
			Title:         "Weekend Acca",
			Description:   &description,
			TotalOdds:     4.35,
			StakePrice:    2000,
			RiskLevel:     RiskMedium,
			Sport:         "football",
			Status:        StatusPublished,
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
			CreatedAt:     time.Now().UTC(),
		},
		legs: []Leg{
			{ID: uuid.New(), BetslipID: betslipID, Position: 1, EventName: "A vs B", MarketType: "match_winner", Selection: "A", Odds: 1.85, CreatedAt: time.Now().UTC()},
		},
		publicTipstersByBetslip: map[uuid.UUID]DiscoveryTipster{
			betslipID: {UserID: tipsterID, DisplayName: "Tipster Prime"},
		},
		publicBookmakersByBetslip: map[uuid.UUID]DiscoveryBookmaker{
			betslipID: {ID: bookmakerID, Name: "Betway", Code: "betway"},
		},
		purchased: true,
	}

	service := NewService(store)
	response, err := service.GetPublishedByID(context.Background(), betslipID, &viewerID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.IsLocked {
		t.Fatalf("expected betslip to be unlocked")
	}
	if response.Description == nil {
		t.Fatalf("expected description to be visible")
	}
	if len(response.Legs) != 1 {
		t.Fatalf("expected legs to be visible, got %d", len(response.Legs))
	}
}

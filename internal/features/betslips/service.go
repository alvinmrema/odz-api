package betslips

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store   Store
	now     func() time.Time
	newUUID func() (uuid.UUID, error)
}

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func NewService(store Store) *Service {
	return &Service{
		store:   store,
		now:     time.Now,
		newUUID: uuid.NewV7,
	}
}

func (s *Service) Create(ctx context.Context, tipsterUserID uuid.UUID, req CreateBetslipRequest) (BetslipResponse, error) {
	bookmakerID, err := uuid.Parse(strings.TrimSpace(req.BookmakerID))
	if err != nil {
		return BetslipResponse{}, ErrBookmakerNotFound
	}

	if _, err := s.requireActiveBookmaker(ctx, bookmakerID); err != nil {
		return BetslipResponse{}, err
	}

	expiresAt, err := parseRequiredTime(req.ExpiresAt)
	if err != nil {
		return BetslipResponse{}, err
	}

	now := s.now().UTC()
	betslipID, err := s.newUUID()
	if err != nil {
		return BetslipResponse{}, err
	}

	betslip := CreateBetslip{
		ID:            betslipID,
		TipsterUserID: tipsterUserID,
		BookmakerID:   bookmakerID,
		Title:         strings.TrimSpace(req.Title),
		Description:   trimmedNullable(req.Description),
		TotalOdds:     req.TotalOdds,
		StakePrice:    req.StakePrice,
		RiskLevel:     req.RiskLevel,
		Sport:         strings.TrimSpace(req.Sport),
		Status:        StatusDraft,
		ExpiresAt:     expiresAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.store.InsertBetslip(ctx, betslip); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) GetByID(ctx context.Context, tipsterUserID, betslipID uuid.UUID) (BetslipResponse, error) {
	betslip, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}

	legs, err := s.store.ListLegs(ctx, betslip.ID)
	if err != nil {
		return BetslipResponse{}, err
	}

	return betslipResponse(*betslip, legs), nil
}

func (s *Service) ListPublished(ctx context.Context, query DiscoveryQuery) (DiscoveryListResponse, error) {
	filter, err := s.buildDiscoveryFilter(query)
	if err != nil {
		return DiscoveryListResponse{}, err
	}

	betslips, legsByBetslip, tipstersByBetslip, bookmakersByBetslip, total, err := s.store.ListPublishedBetslips(ctx, filter)
	if err != nil {
		return DiscoveryListResponse{}, err
	}

	response := DiscoveryListResponse{
		Betslips: make([]DiscoveryBetslipResponse, 0, len(betslips)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	performances := make(map[uuid.UUID]TipsterPerformance)
	for _, betslip := range betslips {
		tipster := tipstersByBetslip[betslip.ID]
		performance, ok := performances[tipster.UserID]
		if !ok {
			resolved, err := s.store.GetTipsterPerformanceByUserID(ctx, tipster.UserID)
			if err != nil {
				return DiscoveryListResponse{}, err
			}
			performance = *resolved
			performances[tipster.UserID] = performance
		}
		bookmaker := bookmakersByBetslip[betslip.ID]
		response.Betslips = append(response.Betslips, discoveryBetslipResponse(
			betslip,
			legsByBetslip[betslip.ID],
			tipster,
			performance,
			bookmaker,
			DiscoveryAccess{
				IsExpired:   false,
				IsPurchased: false,
				IsLocked:    true,
			},
		))
	}

	return response, nil
}

func (s *Service) GetPublishedByID(ctx context.Context, betslipID uuid.UUID, viewerUserID *uuid.UUID) (DiscoveryBetslipResponse, error) {
	betslip, tipster, bookmaker, err := s.store.GetPublishedBetslipByID(ctx, betslipID)
	if err != nil {
		return DiscoveryBetslipResponse{}, err
	}

	legs, err := s.store.ListLegs(ctx, betslip.ID)
	if err != nil {
		return DiscoveryBetslipResponse{}, err
	}

	performance, err := s.store.GetTipsterPerformanceByUserID(ctx, tipster.UserID)
	if err != nil {
		return DiscoveryBetslipResponse{}, err
	}

	access := DiscoveryAccess{
		ViewerUserID: viewerUserID,
		IsExpired:    !betslip.ExpiresAt.After(s.now().UTC()),
	}
	if !access.IsExpired && viewerUserID != nil {
		purchased, err := s.store.HasSuccessfulPurchase(ctx, *viewerUserID, betslip.ID)
		if err != nil {
			return DiscoveryBetslipResponse{}, err
		}
		access.IsPurchased = purchased
	}
	access.IsLocked = !access.IsExpired && !access.IsPurchased

	return discoveryBetslipResponse(*betslip, legs, *tipster, *performance, *bookmaker, access), nil
}

func (s *Service) Update(ctx context.Context, tipsterUserID, betslipID uuid.UUID, req UpdateBetslipRequest) (BetslipResponse, error) {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if current.Status != StatusDraft {
		return BetslipResponse{}, ErrNotDraft
	}

	update := BetslipUpdate{
		ID:            betslipID,
		TipsterUserID: tipsterUserID,
		UpdatedAt:     s.now().UTC(),
	}

	if req.BookmakerID != nil {
		bookmakerID, err := uuid.Parse(strings.TrimSpace(*req.BookmakerID))
		if err != nil {
			return BetslipResponse{}, ErrBookmakerNotFound
		}
		if _, err := s.requireActiveBookmaker(ctx, bookmakerID); err != nil {
			return BetslipResponse{}, err
		}
		update.SetBookmakerID = true
		update.BookmakerID = &bookmakerID
	}
	if req.Title != nil {
		value := strings.TrimSpace(*req.Title)
		update.SetTitle = true
		update.Title = &value
	}
	if req.Description != nil {
		update.SetDescription = true
		update.Description = trimmedNullable(req.Description)
	}
	if req.TotalOdds != nil {
		update.SetTotalOdds = true
		update.TotalOdds = req.TotalOdds
	}
	if req.StakePrice != nil {
		update.SetStakePrice = true
		update.StakePrice = req.StakePrice
	}
	if req.RiskLevel != nil {
		update.SetRiskLevel = true
		update.RiskLevel = req.RiskLevel
	}
	if req.Sport != nil {
		value := strings.TrimSpace(*req.Sport)
		update.SetSport = true
		update.Sport = &value
	}
	if req.ExpiresAt != nil {
		parsed, err := parseRequiredTime(*req.ExpiresAt)
		if err != nil {
			return BetslipResponse{}, err
		}
		update.SetExpiresAt = true
		update.ExpiresAt = &parsed
	}

	if !update.SetBookmakerID && !update.SetTitle && !update.SetDescription && !update.SetTotalOdds &&
		!update.SetStakePrice && !update.SetRiskLevel && !update.SetSport && !update.SetExpiresAt {
		return BetslipResponse{}, ErrNoFieldsToUpdate
	}

	if update.SetTitle && (update.Title == nil || *update.Title == "") {
		return BetslipResponse{}, ErrNoFieldsToUpdate
	}
	if update.SetSport && (update.Sport == nil || *update.Sport == "") {
		return BetslipResponse{}, ErrNoFieldsToUpdate
	}

	if err := s.store.UpdateBetslipDraft(ctx, update); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) Delete(ctx context.Context, tipsterUserID, betslipID uuid.UUID) error {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return err
	}
	if current.Status != StatusDraft {
		return ErrNotDraft
	}

	return s.store.DeleteDraftBetslip(ctx, betslipID, tipsterUserID)
}

func (s *Service) AddLeg(ctx context.Context, tipsterUserID, betslipID uuid.UUID, req CreateLegRequest) (BetslipResponse, error) {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if current.Status != StatusDraft {
		return BetslipResponse{}, ErrNotDraft
	}

	eventStartsAt, err := parseOptionalTime(req.EventStartsAt)
	if err != nil {
		return BetslipResponse{}, err
	}

	legID, err := s.newUUID()
	if err != nil {
		return BetslipResponse{}, err
	}

	leg := CreateLeg{
		ID:            legID,
		BetslipID:     betslipID,
		Position:      req.Position,
		EventName:     strings.TrimSpace(req.EventName),
		MarketType:    strings.TrimSpace(req.MarketType),
		Selection:     strings.TrimSpace(req.Selection),
		Odds:          req.Odds,
		EventStartsAt: eventStartsAt,
		CreatedAt:     s.now().UTC(),
	}

	if err := s.store.InsertLeg(ctx, leg); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) UpdateLeg(ctx context.Context, tipsterUserID, betslipID, legID uuid.UUID, req UpdateLegRequest) (BetslipResponse, error) {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if current.Status != StatusDraft {
		return BetslipResponse{}, ErrNotDraft
	}
	if _, err := s.store.GetLegByID(ctx, legID, betslipID); err != nil {
		return BetslipResponse{}, err
	}

	update := LegUpdate{
		ID:        legID,
		BetslipID: betslipID,
	}
	if req.Position != nil {
		update.SetPosition = true
		update.Position = req.Position
	}
	if req.EventName != nil {
		value := strings.TrimSpace(*req.EventName)
		update.SetEventName = true
		update.EventName = &value
	}
	if req.MarketType != nil {
		value := strings.TrimSpace(*req.MarketType)
		update.SetMarketType = true
		update.MarketType = &value
	}
	if req.Selection != nil {
		value := strings.TrimSpace(*req.Selection)
		update.SetSelection = true
		update.Selection = &value
	}
	if req.Odds != nil {
		update.SetOdds = true
		update.Odds = req.Odds
	}
	if req.EventStartsAt != nil {
		update.SetEventStartsAt = true
		parsed, err := parseOptionalTime(req.EventStartsAt)
		if err != nil {
			return BetslipResponse{}, err
		}
		update.EventStartsAt = parsed
	}

	if !update.SetPosition && !update.SetEventName && !update.SetMarketType && !update.SetSelection && !update.SetOdds && !update.SetEventStartsAt {
		return BetslipResponse{}, ErrNoLegFieldsToUpdate
	}
	if update.SetEventName && (update.EventName == nil || *update.EventName == "") {
		return BetslipResponse{}, ErrNoLegFieldsToUpdate
	}
	if update.SetMarketType && (update.MarketType == nil || *update.MarketType == "") {
		return BetslipResponse{}, ErrNoLegFieldsToUpdate
	}
	if update.SetSelection && (update.Selection == nil || *update.Selection == "") {
		return BetslipResponse{}, ErrNoLegFieldsToUpdate
	}

	if err := s.store.UpdateLeg(ctx, update); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) DeleteLeg(ctx context.Context, tipsterUserID, betslipID, legID uuid.UUID) (BetslipResponse, error) {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if current.Status != StatusDraft {
		return BetslipResponse{}, ErrNotDraft
	}
	if err := s.store.DeleteLeg(ctx, legID, betslipID); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) Publish(ctx context.Context, tipsterUserID, betslipID uuid.UUID) (BetslipResponse, error) {
	current, err := s.store.GetBetslipByIDForTipster(ctx, betslipID, tipsterUserID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if current.Status != StatusDraft {
		return BetslipResponse{}, ErrNotDraft
	}
	if current.ExpiresAt.UTC().Before(s.now().UTC()) {
		return BetslipResponse{}, ErrCannotPublishExpired
	}
	if _, err := s.requireActiveBookmaker(ctx, current.BookmakerID); err != nil {
		return BetslipResponse{}, err
	}

	legsCount, err := s.store.CountLegs(ctx, betslipID)
	if err != nil {
		return BetslipResponse{}, err
	}
	if legsCount == 0 {
		return BetslipResponse{}, ErrCannotPublishWithoutLegs
	}

	now := s.now().UTC()
	if err := s.store.PublishBetslip(ctx, PublishUpdate{
		ID:            betslipID,
		TipsterUserID: tipsterUserID,
		Status:        StatusPublished,
		PublishedAt:   now,
		UpdatedAt:     now,
	}); err != nil {
		return BetslipResponse{}, err
	}

	return s.GetByID(ctx, tipsterUserID, betslipID)
}

func (s *Service) requireActiveBookmaker(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error) {
	bookmaker, err := s.store.GetBookmakerByID(ctx, bookmakerID)
	if err != nil {
		return nil, err
	}
	if !bookmaker.IsActive {
		return nil, ErrInactiveBookmaker
	}
	return bookmaker, nil
}

func betslipResponse(betslip Betslip, legs []Leg) BetslipResponse {
	var publishedAt *string
	if betslip.PublishedAt != nil {
		value := betslip.PublishedAt.UTC().Format(time.RFC3339)
		publishedAt = &value
	}

	response := BetslipResponse{
		ID:            betslip.ID.String(),
		TipsterUserID: betslip.TipsterUserID.String(),
		BookmakerID:   betslip.BookmakerID.String(),
		Title:         betslip.Title,
		Description:   betslip.Description,
		TotalOdds:     betslip.TotalOdds,
		StakePrice:    betslip.StakePrice,
		RiskLevel:     string(betslip.RiskLevel),
		Sport:         betslip.Sport,
		Status:        string(betslip.Status),
		ExpiresAt:     betslip.ExpiresAt.UTC().Format(time.RFC3339),
		PublishedAt:   publishedAt,
		CreatedAt:     betslip.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     betslip.UpdatedAt.UTC().Format(time.RFC3339),
		Legs:          make([]LegResponse, 0, len(legs)),
	}

	for _, leg := range legs {
		var eventStartsAt *string
		if leg.EventStartsAt != nil {
			value := leg.EventStartsAt.UTC().Format(time.RFC3339)
			eventStartsAt = &value
		}
		response.Legs = append(response.Legs, LegResponse{
			ID:            leg.ID.String(),
			BetslipID:     leg.BetslipID.String(),
			Position:      leg.Position,
			EventName:     leg.EventName,
			MarketType:    leg.MarketType,
			Selection:     leg.Selection,
			Odds:          leg.Odds,
			EventStartsAt: eventStartsAt,
			CreatedAt:     leg.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return response
}

func discoveryBetslipResponse(betslip Betslip, legs []Leg, tipster DiscoveryTipster, performance TipsterPerformance, bookmaker DiscoveryBookmaker, access DiscoveryAccess) DiscoveryBetslipResponse {
	var publishedAt *string
	if betslip.PublishedAt != nil {
		value := betslip.PublishedAt.UTC().Format(time.RFC3339)
		publishedAt = &value
	}

	description := betslip.Description
	if access.IsLocked {
		description = nil
	}

	response := DiscoveryBetslipResponse{
		ID:          betslip.ID.String(),
		Title:       betslip.Title,
		Description: description,
		TotalOdds:   betslip.TotalOdds,
		StakePrice:  betslip.StakePrice,
		RiskLevel:   string(betslip.RiskLevel),
		Sport:       betslip.Sport,
		ExpiresAt:   betslip.ExpiresAt.UTC().Format(time.RFC3339),
		PublishedAt: publishedAt,
		CreatedAt:   betslip.CreatedAt.UTC().Format(time.RFC3339),
		IsExpired:   access.IsExpired,
		IsPurchased: access.IsPurchased,
		IsLocked:    access.IsLocked,
		Tipster: DiscoveryTipsterResponse{
			UserID:      tipster.UserID.String(),
			DisplayName: tipster.DisplayName,
			Performance: TipsterPerformanceResponse{
				PublishedBetslips: performance.PublishedBetslips,
				SettledBetslips:   performance.SettledBetslips,
				WonBetslips:       performance.WonBetslips,
				LostBetslips:      performance.LostBetslips,
				VoidBetslips:      performance.VoidBetslips,
				BetslipWinRate:    performance.BetslipWinRate,
				AverageOdds:       performance.AverageOdds,
				RecentForm:        performance.RecentForm,
				SettledLegs:       performance.SettledLegs,
				WonLegs:           performance.WonLegs,
				LostLegs:          performance.LostLegs,
				VoidLegs:          performance.VoidLegs,
				LegWinRate:        performance.LegWinRate,
			},
		},
		Bookmaker: DiscoveryBookmakerResponse{
			ID:   bookmaker.ID.String(),
			Name: bookmaker.Name,
			Code: bookmaker.Code,
		},
		Legs: make([]LegResponse, 0, len(legs)),
	}
	if access.IsLocked {
		return response
	}
	for _, leg := range legs {
		var eventStartsAt *string
		if leg.EventStartsAt != nil {
			value := leg.EventStartsAt.UTC().Format(time.RFC3339)
			eventStartsAt = &value
		}
		response.Legs = append(response.Legs, LegResponse{
			ID:            leg.ID.String(),
			BetslipID:     leg.BetslipID.String(),
			Position:      leg.Position,
			EventName:     leg.EventName,
			MarketType:    leg.MarketType,
			Selection:     leg.Selection,
			Odds:          leg.Odds,
			EventStartsAt: eventStartsAt,
			CreatedAt:     leg.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return response
}

func (s *Service) buildDiscoveryFilter(query DiscoveryQuery) (DiscoveryFilter, error) {
	filter := DiscoveryFilter{
		Limit:  normalizeListLimit(query.Limit),
		Offset: normalizeListOffset(query.Offset),
		Now:    s.now().UTC(),
	}
	if strings.TrimSpace(query.Q) != "" {
		value := strings.TrimSpace(query.Q)
		filter.Query = &value
	}
	if strings.TrimSpace(query.BookmakerID) != "" {
		value, err := uuid.Parse(strings.TrimSpace(query.BookmakerID))
		if err != nil {
			return DiscoveryFilter{}, ErrInvalidFilter
		}
		filter.BookmakerID = &value
	}
	if strings.TrimSpace(query.TipsterUserID) != "" {
		value, err := uuid.Parse(strings.TrimSpace(query.TipsterUserID))
		if err != nil {
			return DiscoveryFilter{}, ErrInvalidFilter
		}
		filter.TipsterUserID = &value
	}
	if strings.TrimSpace(query.Sport) != "" {
		value := strings.TrimSpace(query.Sport)
		filter.Sport = &value
	}
	if strings.TrimSpace(query.RiskLevel) != "" {
		value := RiskLevel(strings.TrimSpace(query.RiskLevel))
		switch value {
		case RiskLow, RiskMedium, RiskHigh:
			filter.RiskLevel = &value
		default:
			return DiscoveryFilter{}, ErrInvalidFilter
		}
	}
	return filter, nil
}

func normalizeListLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	if limit > maxListLimit {
		return maxListLimit
	}
	return limit
}

func normalizeListOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

func parseRequiredTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, ErrInvalidTimeFormat
	}
	return parsed.UTC(), nil
}

func parseOptionalTime(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, trimmed)
	if err != nil {
		return nil, ErrInvalidTimeFormat
	}
	utc := parsed.UTC()
	return &utc, nil
}

func trimmedNullable(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

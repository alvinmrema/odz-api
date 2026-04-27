package adminbetslips

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type Service struct {
	store   Store
	now     func() time.Time
	newUUID func() (uuid.UUID, error)
}

func NewService(store Store) *Service {
	return &Service{
		store:   store,
		now:     time.Now,
		newUUID: uuid.NewV7,
	}
}

func (s *Service) List(ctx context.Context, query, status, resultStatus string, limit, offset int) (BetslipListResponse, error) {
	filter, err := buildListFilter(query, status, resultStatus, limit, offset)
	if err != nil {
		return BetslipListResponse{}, err
	}

	records, total, err := s.store.List(ctx, filter)
	if err != nil {
		return BetslipListResponse{}, err
	}

	response := BetslipListResponse{
		Betslips: make([]BetslipResponse, 0, len(records)),
		Pagination: Pagination{
			Total:  total,
			Limit:  filter.Limit,
			Offset: filter.Offset,
		},
	}
	for _, record := range records {
		response.Betslips = append(response.Betslips, betslipResponse(record))
	}
	return response, nil
}

func (s *Service) GetByID(ctx context.Context, betslipID uuid.UUID) (BetslipResponse, error) {
	record, err := s.store.GetByID(ctx, betslipID)
	if err != nil {
		return BetslipResponse{}, err
	}
	return betslipResponse(*record), nil
}

func (s *Service) SettleLeg(ctx context.Context, adminID, betslipID, legID uuid.UUID, req SettleLegRequest, userAgent, ipAddress string) (BetslipResponse, error) {
	now := s.now().UTC()
	update := SettlementUpdate{
		BetslipID:    betslipID,
		LegID:        legID,
		ResultStatus: req.ResultStatus,
	}
	if req.ResultStatus != ResultPending {
		update.SettledAt = &now
		adminIDCopy := adminID
		update.SettledByAdminID = &adminIDCopy
	}

	record, err := s.store.ApplyLegSettlement(ctx, update)
	if err != nil {
		return BetslipResponse{}, err
	}

	if err := s.recordAudit(ctx, adminID, legID, map[string]any{
		"betslip_id":            betslipID,
		"leg_result_status":     req.ResultStatus,
		"betslip_result_status": record.Betslip.ResultStatus,
	}, userAgent, ipAddress); err != nil {
		return BetslipResponse{}, err
	}

	return betslipResponse(*record), nil
}

func (s *Service) recordAudit(ctx context.Context, adminID, legID uuid.UUID, details map[string]any, userAgent, ipAddress string) error {
	id, err := s.newUUID()
	if err != nil {
		return err
	}

	var serializedDetails *string
	if details != nil {
		payload, err := json.Marshal(details)
		if err != nil {
			return err
		}
		value := string(payload)
		serializedDetails = &value
	}

	var userAgentPtr *string
	if userAgent != "" {
		userAgentPtr = &userAgent
	}
	var ipAddressPtr *string
	if ipAddress != "" {
		ipAddressPtr = &ipAddress
	}
	adminIDCopy := adminID
	legIDCopy := legID

	return s.store.InsertAuditLog(ctx, AuditLog{
		ID:           id,
		AdminID:      &adminIDCopy,
		Action:       "betslip_leg.settled",
		ResourceType: "betslip_leg",
		ResourceID:   &legIDCopy,
		Details:      serializedDetails,
		IPAddress:    ipAddressPtr,
		UserAgent:    userAgentPtr,
		CreatedAt:    s.now().UTC(),
	})
}

func buildListFilter(query, status, resultStatus string, limit, offset int) (ListFilter, error) {
	filter := ListFilter{
		Limit:  normalizeListLimit(limit),
		Offset: normalizeListOffset(offset),
	}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		filter.Query = &trimmed
	}
	if trimmed := strings.TrimSpace(status); trimmed != "" {
		value := BetslipStatus(trimmed)
		switch value {
		case BetslipStatusDraft, BetslipStatusPublished, BetslipStatusExpired, BetslipStatusArchived:
			filter.Status = &value
		default:
			return ListFilter{}, ErrInvalidFilter
		}
	}
	if trimmed := strings.TrimSpace(resultStatus); trimmed != "" {
		value := ResultStatus(trimmed)
		switch value {
		case ResultPending, ResultWon, ResultLost, ResultVoid:
			filter.ResultStatus = &value
		default:
			return ListFilter{}, ErrInvalidFilter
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

func betslipResponse(record BetslipRecord) BetslipResponse {
	var publishedAt *string
	if record.Betslip.PublishedAt != nil {
		value := record.Betslip.PublishedAt.UTC().Format(time.RFC3339)
		publishedAt = &value
	}
	var settledAt *string
	if record.Betslip.SettledAt != nil {
		value := record.Betslip.SettledAt.UTC().Format(time.RFC3339)
		settledAt = &value
	}
	var settledByAdminID *string
	if record.Betslip.SettledByAdminID != nil {
		value := record.Betslip.SettledByAdminID.String()
		settledByAdminID = &value
	}

	response := BetslipResponse{
		ID:               record.Betslip.ID.String(),
		TipsterUserID:    record.Betslip.TipsterUserID.String(),
		BookmakerID:      record.Betslip.BookmakerID.String(),
		Title:            record.Betslip.Title,
		Description:      record.Betslip.Description,
		TotalOdds:        record.Betslip.TotalOdds,
		StakePrice:       record.Betslip.StakePrice,
		RiskLevel:        record.Betslip.RiskLevel,
		Sport:            record.Betslip.Sport,
		Status:           string(record.Betslip.Status),
		ResultStatus:     string(record.Betslip.ResultStatus),
		ExpiresAt:        record.Betslip.ExpiresAt.UTC().Format(time.RFC3339),
		PublishedAt:      publishedAt,
		SettledAt:        settledAt,
		SettledByAdminID: settledByAdminID,
		CreatedAt:        record.Betslip.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        record.Betslip.UpdatedAt.UTC().Format(time.RFC3339),
		Tipster: TipsterSummaryResponse{
			UserID:      record.Tipster.UserID.String(),
			DisplayName: record.Tipster.DisplayName,
		},
		Bookmaker: BookmakerSummaryResponse{
			ID:   record.Bookmaker.ID.String(),
			Name: record.Bookmaker.Name,
			Code: record.Bookmaker.Code,
		},
		Legs: make([]LegResponse, 0, len(record.Legs)),
	}

	for _, leg := range record.Legs {
		var eventStartsAt *string
		if leg.EventStartsAt != nil {
			value := leg.EventStartsAt.UTC().Format(time.RFC3339)
			eventStartsAt = &value
		}
		var legSettledAt *string
		if leg.SettledAt != nil {
			value := leg.SettledAt.UTC().Format(time.RFC3339)
			legSettledAt = &value
		}
		var legSettledByAdminID *string
		if leg.SettledByAdminID != nil {
			value := leg.SettledByAdminID.String()
			legSettledByAdminID = &value
		}

		response.Legs = append(response.Legs, LegResponse{
			ID:               leg.ID.String(),
			BetslipID:        leg.BetslipID.String(),
			Position:         leg.Position,
			EventName:        leg.EventName,
			MarketType:       leg.MarketType,
			Selection:        leg.Selection,
			Odds:             leg.Odds,
			EventStartsAt:    eventStartsAt,
			ResultStatus:     string(leg.ResultStatus),
			SettledAt:        legSettledAt,
			SettledByAdminID: legSettledByAdminID,
			CreatedAt:        leg.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return response
}

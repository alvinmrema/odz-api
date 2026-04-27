package adminbetslips

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	record    *BetslipRecord
	records   []BetslipRecord
	total     int
	updated   SettlementUpdate
	auditLogs []AuditLog
	err       error
}

func (f *fakeStore) List(ctx context.Context, filter ListFilter) ([]BetslipRecord, int, error) {
	_ = ctx
	_ = filter
	return f.records, f.total, f.err
}

func (f *fakeStore) GetByID(ctx context.Context, betslipID uuid.UUID) (*BetslipRecord, error) {
	_ = ctx
	_ = betslipID
	if f.err != nil {
		return nil, f.err
	}
	if f.record == nil {
		return nil, ErrNotFound
	}
	record := *f.record
	return &record, nil
}

func (f *fakeStore) ApplyLegSettlement(ctx context.Context, update SettlementUpdate) (*BetslipRecord, error) {
	_ = ctx
	f.updated = update
	if f.err != nil {
		return nil, f.err
	}
	if f.record == nil {
		return nil, ErrNotFound
	}
	record := *f.record
	record.Betslip.ResultStatus = deriveBetslipSettlement(record.Legs).ResultStatus
	for idx := range record.Legs {
		if record.Legs[idx].ID == update.LegID {
			record.Legs[idx].ResultStatus = update.ResultStatus
			record.Legs[idx].SettledAt = update.SettledAt
			record.Legs[idx].SettledByAdminID = update.SettledByAdminID
		}
	}
	record.Betslip.ResultStatus = deriveBetslipSettlement(record.Legs).ResultStatus
	f.record = &record
	return &record, nil
}

func (f *fakeStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	_ = ctx
	f.auditLogs = append(f.auditLogs, auditLog)
	return f.err
}

func TestServiceSettleLegDerivesBetslipResult(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	legID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d3")
	store := &fakeStore{
		record: &BetslipRecord{
			Betslip: Betslip{
				ID:           betslipID,
				Status:       BetslipStatusPublished,
				ResultStatus: ResultPending,
				CreatedAt:    time.Now().UTC(),
				UpdatedAt:    time.Now().UTC(),
			},
			Legs: []Leg{
				{ID: legID, BetslipID: betslipID, ResultStatus: ResultPending, CreatedAt: time.Now().UTC()},
			},
		},
	}

	service := NewService(store)
	response, err := service.SettleLeg(context.Background(), adminID, betslipID, legID, SettleLegRequest{ResultStatus: ResultWon}, "", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.ResultStatus != string(ResultWon) {
		t.Fatalf("expected overall result won, got %q", response.ResultStatus)
	}
	if len(store.auditLogs) != 1 {
		t.Fatalf("expected 1 audit log, got %d", len(store.auditLogs))
	}
}

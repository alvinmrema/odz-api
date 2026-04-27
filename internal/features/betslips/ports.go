package betslips

import (
	"context"

	"github.com/google/uuid"
)

type Store interface {
	GetBookmakerByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error)
	GetTipsterPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*TipsterPerformance, error)
	InsertBetslip(ctx context.Context, betslip CreateBetslip) error
	GetBetslipByIDForTipster(ctx context.Context, betslipID, tipsterUserID uuid.UUID) (*Betslip, error)
	GetPublishedBetslipByID(ctx context.Context, betslipID uuid.UUID) (*Betslip, *DiscoveryTipster, *DiscoveryBookmaker, error)
	ListPublishedBetslips(ctx context.Context, filter DiscoveryFilter) ([]Betslip, map[uuid.UUID][]Leg, map[uuid.UUID]DiscoveryTipster, map[uuid.UUID]DiscoveryBookmaker, int, error)
	HasSuccessfulPurchase(ctx context.Context, userID, betslipID uuid.UUID) (bool, error)
	DeleteDraftBetslip(ctx context.Context, betslipID, tipsterUserID uuid.UUID) error
	UpdateBetslipDraft(ctx context.Context, update BetslipUpdate) error
	PublishBetslip(ctx context.Context, update PublishUpdate) error
	ListLegs(ctx context.Context, betslipID uuid.UUID) ([]Leg, error)
	CountLegs(ctx context.Context, betslipID uuid.UUID) (int, error)
	InsertLeg(ctx context.Context, leg CreateLeg) error
	GetLegByID(ctx context.Context, legID, betslipID uuid.UUID) (*Leg, error)
	UpdateLeg(ctx context.Context, update LegUpdate) error
	DeleteLeg(ctx context.Context, legID, betslipID uuid.UUID) error
}

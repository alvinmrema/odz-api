package purchases

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestHandlerCreatePurchaseRequest(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		user:    &User{ID: userID, Status: UserStatusActive},
		betslip: &Betslip{ID: betslipID, StakePrice: 2000, ExpiresAt: time.Now().UTC().Add(time.Hour)},
	}
	service := NewService(store, &fakeProvider{
		result: CollectionInitiationResult{
			ProviderTransactionID: "txn-123",
			Status:                StatusPendingCustomer,
		},
	}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/betslips/"+betslipID.String()+"/purchase-requests", bytes.NewBufferString(`{"phone_number":"255712345678","mno":"vodacom"}`))
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("betslipID", betslipID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandlerHandleTemboWebhook(t *testing.T) {
	t.Parallel()

	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		record: &PurchaseRequest{
			ID:                uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1"),
			ProviderReference: "pr_123",
		},
	}
	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:4000", "", 2000)
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/payment-callbacks/tembo", bytes.NewBufferString(`{"timestamp":"2026-04-11T10:00:00Z","signature":"","payload":{"event":"transaction.created","transaction":{"id":"tembo-1","reference":"pr_123","status":"success"}}}`))
	rec := httptest.NewRecorder()

	handler.HandleTemboWebhook(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandlerListPurchases(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7911")
	purchaseID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7912")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7913")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		purchases: []Purchase{
			{
				ID:          purchaseID,
				UserID:      userID,
				BetslipID:   betslipID,
				Amount:      2000,
				PurchasedAt: time.Now().UTC(),
				CreatedAt:   time.Now().UTC(),
				Betslip: PurchasedBetslip{
					ID:                 betslipID,
					Title:              "Weekend Acca",
					Sport:              "football",
					ExpiresAt:          time.Now().UTC().Add(time.Hour),
					TipsterUserID:      uuid.New(),
					TipsterDisplayName: "Tipster Prime",
					BookmakerID:        uuid.New(),
					BookmakerName:      "Betway",
					BookmakerCode:      "betway",
				},
			},
		},
		total: 1,
	}
	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:3000", "", 2000)
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/purchases", nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	rec := httptest.NewRecorder()

	handler.ListPurchases(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandlerGetPurchasedBetslipByID(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7931")
	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d7932")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	description := "Unlocked betslip"
	store := &fakeStore{
		purchasedBetslip: &PurchasedBetslip{
			ID:                 betslipID,
			Title:              "Weekend Acca",
			Description:        &description,
			TotalOdds:          4.35,
			StakePrice:         2500,
			RiskLevel:          "medium",
			Sport:              "football",
			ExpiresAt:          time.Now().UTC().Add(time.Hour),
			TipsterUserID:      uuid.New(),
			TipsterDisplayName: "Tipster Prime",
			BookmakerID:        uuid.New(),
			BookmakerName:      "Betway",
			BookmakerCode:      "betway",
			Legs: []PurchasedLeg{
				{ID: uuid.New(), BetslipID: betslipID, Position: 1, EventName: "A vs B", MarketType: "match_winner", Selection: "A", Odds: 1.85, CreatedAt: time.Now().UTC()},
			},
		},
	}
	service := NewService(store, &fakeProvider{}, "temboplus", "TZS", 10*time.Minute, "http://localhost:3000", "", 2000)
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/purchased-betslips/"+betslipID.String(), nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("betslipID", betslipID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.GetPurchasedBetslipByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

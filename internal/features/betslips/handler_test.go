package betslips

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

func TestHandlerCreate(t *testing.T) {
	t.Parallel()

	tipsterID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	bookmakerID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		bookmaker: &Bookmaker{ID: bookmakerID, Name: "Betway", Code: "betway", IsActive: true},
	}
	service := NewService(store)
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil, nil)

	body := bytes.NewBufferString(`{"bookmaker_id":"` + bookmakerID.String() + `","title":"Weekend Acca","total_odds":4.35,"stake_price":2000,"risk_level":"medium","sport":"football","expires_at":"` + time.Now().UTC().Add(time.Hour).Format(time.RFC3339) + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/betslips", body)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: tipsterID}))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.inserted.Title != "Weekend Acca" {
		t.Fatalf("expected title Weekend Acca, got %q", store.inserted.Title)
	}
}

func TestHandlerDelete(t *testing.T) {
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
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil, nil)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/betslips/"+betslipID.String(), nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: tipsterID}))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("betslipID", betslipID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.Delete(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.deletedBetslipID != betslipID {
		t.Fatalf("expected deleted betslip ID %s, got %s", betslipID, store.deletedBetslipID)
	}
}

func TestHandlerListPublished(t *testing.T) {
	t.Parallel()

	betslipID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		publicBetslips: []Betslip{
			{ID: betslipID, TipsterUserID: uuid.New(), BookmakerID: uuid.New(), Title: "Weekend Acca", TotalOdds: 4.35, StakePrice: 2000, RiskLevel: RiskMedium, Sport: "football", Status: StatusPublished, ExpiresAt: time.Now().UTC().Add(time.Hour), CreatedAt: time.Now().UTC()},
		},
		publicTipstersByBetslip: map[uuid.UUID]DiscoveryTipster{
			betslipID: {UserID: uuid.New(), DisplayName: "Tipster Prime"},
		},
		publicBookmakersByBetslip: map[uuid.UUID]DiscoveryBookmaker{
			betslipID: {ID: uuid.New(), Name: "Betway", Code: "betway"},
		},
		publicLegsByBetslip: map[uuid.UUID][]Leg{},
		listTotal:           1,
	}
	service := NewService(store)
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/betslips?sport=football", nil)
	rec := httptest.NewRecorder()

	handler.ListPublished(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

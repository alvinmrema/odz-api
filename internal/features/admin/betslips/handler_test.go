package adminbetslips

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	adminauth "github.com/alvinmrema/odz-api/internal/features/admin/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestHandlerSettleLeg(t *testing.T) {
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
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodPatch, "/admin/v1/betslips/"+betslipID.String()+"/legs/"+legID.String()+"/settlement", bytes.NewBufferString(`{"result_status":"won"}`))
	req = req.WithContext(adminauth.ContextWithAuthenticatedClaims(req.Context(), &adminauth.AccessTokenClaims{AdminID: adminID}))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("betslipID", betslipID.String())
	routeContext.URLParams.Add("legID", legID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.SettleLeg(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.updated.ResultStatus != ResultWon {
		t.Fatalf("expected leg result won, got %q", store.updated.ResultStatus)
	}
}

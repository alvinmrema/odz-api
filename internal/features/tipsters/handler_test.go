package tipsters

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func TestHandlerGetMe(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Status:        StatusActive,
			EmailVerified: true,
		},
	}
	handler := NewHandler(base, NewService(store), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tipsters/me", nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	req = req.WithContext(withProfile(req.Context(), store.profile))
	rec := httptest.NewRecorder()

	handler.GetMe(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data := payload["data"].(map[string]any)
	if data["display_name"] != "Alvin Pro" {
		t.Fatalf("expected display_name Alvin Pro, got %#v", data["display_name"])
	}
	performance := data["performance"].(map[string]any)
	if performance["published_betslips"] != float64(0) {
		t.Fatalf("expected zero-value performance summary, got %#v", performance)
	}
}

func TestHandlerListPublic(t *testing.T) {
	t.Parallel()

	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		publicList: []Profile{
			{
				UserID:      uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4"),
				DisplayName: "Alvin Pro",
				Status:      StatusActive,
				Verified:    true,
			},
		},
		total:       1,
		performance: &PerformanceSummary{PublishedBetslips: 4},
	}
	handler := NewHandler(base, NewService(store), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tipsters?q=alvin", nil)
	rec := httptest.NewRecorder()

	handler.ListPublic(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandlerGetPublicByUserID(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		publicProfile: &Profile{
			UserID:      userID,
			DisplayName: "Alvin Pro",
			Status:      StatusActive,
			Verified:    true,
		},
	}
	handler := NewHandler(base, NewService(store), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tipsters/"+userID.String(), nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("userID", userID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.GetPublicByUserID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestHandlerUpdateMe(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Status:        StatusActive,
			EmailVerified: true,
		},
	}
	handler := NewHandler(base, NewService(store), nil)

	body := bytes.NewBufferString(`{"display_name":"Alvin Prime","bio":"Fresh insights"}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/tipsters/me", body)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	req = req.WithContext(withProfile(req.Context(), store.profile))
	rec := httptest.NewRecorder()

	handler.UpdateMe(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if store.update.DisplayName == nil || *store.update.DisplayName != "Alvin Prime" {
		t.Fatalf("expected display name update to be captured, got %#v", store.update.DisplayName)
	}
}

func TestHandlerStepDown(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	store := &fakeStore{
		profile: &Profile{
			UserID:        userID,
			DisplayName:   "Alvin Pro",
			Status:        StatusActive,
			EmailVerified: true,
		},
	}
	handler := NewHandler(base, NewService(store), nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tipsters/me/step-down", nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{UserID: userID}))
	req = req.WithContext(withProfile(req.Context(), store.profile))
	rec := httptest.NewRecorder()

	handler.StepDown(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.statusUpdate.Status != StatusRevoked {
		t.Fatalf("expected revoked status update, got %q", store.statusUpdate.Status)
	}
}

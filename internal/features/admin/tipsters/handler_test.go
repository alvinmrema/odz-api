package admintipsters

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	adminauth "github.com/alvinmrema/odz-api/internal/features/admin/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestHandlerCreate(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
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
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodPost, "/admin/v1/tipsters", bytes.NewBufferString(`{"user_id":"`+userID.String()+`","display_name":"Tipster Prime"}`))
	req = req.WithContext(adminauth.ContextWithAuthenticatedClaims(req.Context(), &adminauth.AccessTokenClaims{AdminID: adminID}))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.inserted.DisplayName != "Tipster Prime" {
		t.Fatalf("expected display name Tipster Prime, got %q", store.inserted.DisplayName)
	}
}

func TestHandlerDelete(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d2")
	store := &fakeStore{
		profile: &TipsterProfile{
			UserID:      userID,
			DisplayName: "Tipster Prime",
			Status:      TipsterStatusActive,
			User: User{
				ID:       userID,
				Username: "tipster_candidate",
				Phone:    "+255712345678",
				Status:   UserStatusActive,
			},
		},
	}
	service := NewService(store)
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodDelete, "/admin/v1/tipsters/"+userID.String(), nil)
	req = req.WithContext(adminauth.ContextWithAuthenticatedClaims(req.Context(), &adminauth.AccessTokenClaims{AdminID: adminID}))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("userID", userID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	rec := httptest.NewRecorder()

	handler.Delete(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.statusUpdate.Status != TipsterStatusRevoked {
		t.Fatalf("expected revoked status, got %q", store.statusUpdate.Status)
	}
}

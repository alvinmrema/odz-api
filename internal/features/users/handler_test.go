package users

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func newUsersHandler(service *Service) *Handler {
	base := httpbase.New(
		zap.NewNop().Sugar(),
		validator.New(validator.WithRequiredStructEnabled()),
	)
	return NewHandler(base, service, nil)
}

func TestHandlerGetMe(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		getByIDUser: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        StatusActive,
		},
	}

	handler := newUsersHandler(NewService(store))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{
		UserID: userID,
	}))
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
	if data["phone"] != "+255712345678" {
		t.Fatalf("expected phone in response, got %#v", data["phone"])
	}
}

func TestHandlerUpdateMe(t *testing.T) {
	t.Parallel()

	userID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4")
	store := &fakeStore{
		getByIDUser: &User{
			ID:            userID,
			Username:      "alvin",
			Phone:         "+255712345678",
			PhoneVerified: true,
			Status:        StatusActive,
		},
	}

	handler := newUsersHandler(NewService(store))
	body := bytes.NewBufferString(`{"username":"alvinm"}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me", body)
	req = req.WithContext(auth.ContextWithAuthenticatedClaims(req.Context(), &auth.AccessTokenClaims{
		UserID: userID,
	}))
	rec := httptest.NewRecorder()

	handler.UpdateMe(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if store.update.Username == nil || *store.update.Username != "alvinm" {
		t.Fatalf("expected username update to be captured, got %#v", store.update.Username)
	}
}

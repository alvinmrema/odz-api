package adminbookmakers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	adminauth "github.com/alvinmrema/odz-api/internal/features/admin/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestHandlerCreate(t *testing.T) {
	t.Parallel()

	adminID := uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d1")
	store := &fakeStore{}
	service := NewService(store)
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service, nil)

	req := httptest.NewRequest(http.MethodPost, "/admin/v1/bookmakers", bytes.NewBufferString(`{"name":"SportyBet","code":"sportybet"}`))
	req = req.WithContext(adminauth.ContextWithAuthenticatedClaims(req.Context(), &adminauth.AccessTokenClaims{AdminID: adminID}))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if store.created.Name != "SportyBet" {
		t.Fatalf("expected name SportyBet, got %q", store.created.Name)
	}
}

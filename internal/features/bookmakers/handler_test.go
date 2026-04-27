package bookmakers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func TestHandlerList(t *testing.T) {
	t.Parallel()

	store := &fakeStore{}
	service := NewService(store)
	base := httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled()))
	handler := NewHandler(base, service)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookmakers", nil)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

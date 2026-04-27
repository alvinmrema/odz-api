package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func TestHandlerCheck(t *testing.T) {
	t.Parallel()

	base := httpbase.New(
		zap.NewNop().Sugar(),
		validator.New(validator.WithRequiredStructEnabled()),
	)
	handler := NewHandler(base, NewService("1.0.0", "test"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/healthcheck", nil)
	rec := httptest.NewRecorder()

	handler.Check(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON response, got %v", err)
	}

	data, ok := payload["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected response envelope data object, got %#v", payload["data"])
	}

	if data["status"] != "OK" {
		t.Fatalf("expected status OK, got %#v", data["status"])
	}
	if data["env"] != "test" {
		t.Fatalf("expected env test, got %#v", data["env"])
	}
}

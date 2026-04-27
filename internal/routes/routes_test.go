package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func TestMountRegistersFeatureRoutesUnderAPIV1(t *testing.T) {
	t.Parallel()

	handler := Mount(Options{Version: "1.0.0", Environment: "test"}, func(r chi.Router) {
		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestMountAppliesGlobalRequestIDMiddleware(t *testing.T) {
	t.Parallel()

	var requestID string
	handler := Mount(Options{Version: "1.0.0", Environment: "test"}, func(r chi.Router) {
		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			requestID = middleware.GetReqID(r.Context())
			w.WriteHeader(http.StatusNoContent)
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	if requestID == "" {
		t.Fatal("expected request ID to be populated by global middleware")
	}
}

func TestMountRegistersAdminRoutesUnderAdminV1(t *testing.T) {
	t.Parallel()

	handler := Mount(Options{
		Version:     "1.0.0",
		Environment: "test",
		AdminRegistrars: []Registrar{
			func(r chi.Router) {
				r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNoContent)
				})
			},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/v1/ping", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestMountDoesNotServeAdminSwaggerOutsideDevelopment(t *testing.T) {
	t.Parallel()

	handler := Mount(Options{
		Version:     "1.0.0",
		Environment: "test",
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/swagger/index.html", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

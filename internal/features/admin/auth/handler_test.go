package adminauth

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func TestHandlerRequestLoginOTP(t *testing.T) {
	t.Parallel()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("StrongPass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}

	store := &fakeStore{
		admin: &Admin{
			ID:           uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d4"),
			Email:        "admin@example.com",
			PasswordHash: string(passwordHash),
			Status:       StatusActive,
		},
	}
	dispatcher := &fakeDispatcher{}
	service := newTestService(store, dispatcher)
	service.newUUID = func() (uuid.UUID, error) { return uuid.MustParse("018f0f98-4f69-7c7a-b4e0-94f59f2d78d5"), nil }
	service.generateOTP = func() (string, error) { return "123456", nil }

	handler := NewHandler(httpbase.New(zap.NewNop().Sugar(), validator.New(validator.WithRequiredStructEnabled())), service)
	req := httptest.NewRequest(http.MethodPost, "/admin/v1/auth/login", bytes.NewBufferString(`{"email":"admin@example.com","password":"StrongPass123"}`))
	rec := httptest.NewRecorder()

	handler.RequestLoginOTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !dispatcher.called {
		t.Fatal("expected dispatcher to be called")
	}
}

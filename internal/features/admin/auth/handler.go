package adminauth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

type Handler struct {
	base    *httpbase.Base
	service *Service
}

func NewHandler(base *httpbase.Base, service *Service) *Handler {
	return &Handler{
		base:    base,
		service: service,
	}
}

// Admin Authentication godoc
//
//	@Summary		Request admin login code
//	@Description	It verifies admin email and password, then sends an email OTP for second-factor login
//	@Tags			Admin Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		adminauth.LoginRequest	true	"Admin login payload"
//	@Success		200		{object}	adminauth.LoginChallengeEnvelope
//	@Router			/auth/login [post]
func (h *Handler) RequestLoginOTP(w http.ResponseWriter, r *http.Request) {
	var payload LoginRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.RequestLoginOTP(r.Context(), payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Authentication godoc
//
//	@Summary		Verify admin login code
//	@Description	It verifies the admin email OTP and returns an access token plus refresh token
//	@Tags			Admin Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		adminauth.VerifyLoginRequest	true	"Admin login verification payload"
//	@Success		200		{object}	adminauth.AuthResponseEnvelope
//	@Router			/auth/login/verify [post]
func (h *Handler) VerifyLoginOTP(w http.ResponseWriter, r *http.Request) {
	var payload VerifyLoginRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.VerifyLoginOTP(r.Context(), payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Authentication godoc
//
//	@Summary		Refresh admin access token
//	@Description	It exchanges a valid admin refresh token for a new access token and rotated refresh token
//	@Tags			Admin Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		adminauth.RefreshRequest	true	"Admin refresh token payload"
//	@Success		200		{object}	adminauth.AuthResponseEnvelope
//	@Router			/auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var payload RefreshRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Refresh(r.Context(), payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Authentication godoc
//
//	@Summary		Log out of current admin session
//	@Description	It revokes the admin refresh session represented by the supplied refresh token
//	@Tags			Admin Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		adminauth.LogoutRequest	true	"Admin logout payload"
//	@Success		200		{object}	adminauth.MessageEnvelope
//	@Router			/auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var payload LogoutRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.service.Logout(r.Context(), payload, r.UserAgent(), r.RemoteAddr); err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "Admin logged out successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Authentication godoc
//
//	@Summary		Log out of all admin sessions
//	@Description	It revokes all active sessions for the authenticated admin
//	@Tags			Admin Authentication
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Success		200	{object}	adminauth.MessageEnvelope
//	@Router			/auth/logout-all [post]
func (h *Handler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	claims, err := AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	if err := h.service.LogoutAll(r.Context(), claims.AdminID, r.UserAgent(), r.RemoteAddr); err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "All admin sessions revoked successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Authentication godoc
//
//	@Summary		Get current authenticated admin
//	@Description	It returns the currently authenticated admin bootstrap state from the access token context
//	@Tags			Admin Authentication
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Success		200	{object}	adminauth.AdminMeEnvelope
//	@Router			/auth/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims, err := AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetAuthState(r.Context(), *claims)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func authErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidLoginCode), errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrInvalidAccessToken):
		return http.StatusUnauthorized
	case errors.Is(err, ErrExpiredLoginCode), errors.Is(err, ErrConsumedLoginCode), errors.Is(err, ErrLoginAttemptsExceeded):
		return http.StatusBadRequest
	case errors.Is(err, ErrExpiredSession):
		return http.StatusUnauthorized
	case errors.Is(err, ErrAdminSuspended), errors.Is(err, ErrAdminLocked):
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

func bearerTokenFromRequest(r *http.Request) (string, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return "", ErrInvalidAccessToken
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", ErrInvalidAccessToken
	}

	return strings.TrimSpace(parts[1]), nil
}

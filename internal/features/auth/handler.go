package auth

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

// Authentication godoc
//
//	@Summary		Request for an OTP
//	@Description	It requests for an OTP for user authentication
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		auth.RequestOTPRequest	true	"OTP credential"
//	@Success		200		{object}	auth.RequestOTPEnvelope
//	@Router			/auth/otp/request [post]
func (h *Handler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var payload RequestOTPRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.RequestOTP(r.Context(), payload)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Verify OTP and sign in
//	@Description	It verifies a login OTP and returns an access token plus refresh token. Use the access token in Swagger Authorize as `Bearer <access_token>`.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		auth.VerifyOTPRequest	true	"OTP verification payload"
//	@Success		200		{object}	auth.AuthResponseEnvelope
//	@Router			/auth/otp/verify [post]
func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var payload VerifyOTPRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.VerifyOTP(r.Context(), payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Register account explicitly
//	@Description	It registers a new user account after signup OTP verification and returns an access token plus refresh token. Use the access token in Swagger Authorize as `Bearer <access_token>`.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		auth.RegisterRequest	true	"Registration payload"
//	@Success		200		{object}	auth.AuthResponseEnvelope
//	@Router			/auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var payload RegisterRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Register(r.Context(), payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Refresh access token
//	@Description	It exchanges a valid refresh token for a new access token and rotated refresh token. Use the returned access token in Swagger Authorize as `Bearer <access_token>`.
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		auth.RefreshRequest	true	"Refresh token payload"
//	@Success		200		{object}	auth.AuthResponseEnvelope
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

	response, err := h.service.Refresh(r.Context(), payload)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Request email verification code
//	@Description	It sends a verification code to the authenticated user's current email address
//	@Tags			Authentication
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	auth.RequestEmailVerificationEnvelope
//	@Router			/auth/email/request-verification [post]
func (h *Handler) RequestEmailVerification(w http.ResponseWriter, r *http.Request) {
	claims, err := AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.RequestEmailVerification(r.Context(), claims.UserID)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Verify email code
//	@Description	It verifies the code sent to the authenticated user's current email address
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			payload	body		auth.VerifyEmailRequest	true	"Email verification payload"
//	@Success		200		{object}	auth.VerifyEmailEnvelope
//	@Router			/auth/email/verify [post]
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	claims, err := AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload VerifyEmailRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.VerifyEmail(r.Context(), claims.UserID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Log out of current session
//	@Description	It revokes the refresh session represented by the supplied refresh token
//	@Tags			Authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		auth.LogoutRequest	true	"Logout payload"
//	@Success		200		{object}	auth.MessageEnvelope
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

	if err := h.service.Logout(r.Context(), payload); err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "Logged out successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Log out of all sessions
//	@Description	It revokes all active sessions for the authenticated user
//	@Tags			Authentication
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	auth.MessageEnvelope
//	@Router			/auth/logout-all [post]
func (h *Handler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	claims, err := AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	if err := h.service.LogoutAllForUser(r.Context(), claims.UserID); err != nil {
		h.base.ErrorJSON(w, err, authErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "Logged out from all sessions successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Authentication godoc
//
//	@Summary		Get current authenticated user
//	@Description	It returns the currently authenticated user profile from the access token context
//	@Tags			Authentication
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	auth.AuthMeEnvelope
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
	case errors.Is(err, ErrInvalidOTP), errors.Is(err, ErrInvalidRefreshToken), errors.Is(err, ErrInvalidAccessToken):
		return http.StatusUnauthorized
	case errors.Is(err, ErrInvalidEmailVerificationCode):
		return http.StatusUnauthorized
	case errors.Is(err, ErrExpiredOTP), errors.Is(err, ErrConsumedOTP), errors.Is(err, ErrAttemptsExceeded):
		return http.StatusBadRequest
	case errors.Is(err, ErrExpiredEmailVerificationCode), errors.Is(err, ErrConsumedEmailVerificationCode), errors.Is(err, ErrEmailRequired):
		return http.StatusBadRequest
	case errors.Is(err, ErrExpiredSession):
		return http.StatusUnauthorized
	case errors.Is(err, ErrRegistrationRequired), errors.Is(err, ErrUserAlreadyExists), errors.Is(err, ErrEmailAlreadyVerified):
		return http.StatusConflict
	case errors.Is(err, ErrSuspendedUser):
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

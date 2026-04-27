package users

import (
	"errors"
	"net/http"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
)

type Handler struct {
	base               *httpbase.Base
	service            *Service
	requireAccessToken func(http.Handler) http.Handler
}

func NewHandler(base *httpbase.Base, service *Service, requireAccessToken func(http.Handler) http.Handler) *Handler {
	return &Handler{
		base:               base,
		service:            service,
		requireAccessToken: requireAccessToken,
	}
}

// Users godoc
//
//	@Summary		Get current user profile
//	@Description	It returns the authenticated user's profile
//	@Tags			Users
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	users.UserEnvelope
//	@Router			/users/me [get]
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetMe(r.Context(), claims.UserID)
	if err != nil {
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Users godoc
//
//	@Summary		Update current user profile
//	@Description	It updates the authenticated user's basic profile fields
//	@Tags			Users
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			payload	body		users.UpdateMeRequest	true	"Profile update payload"
//	@Success		200		{object}	users.UserEnvelope
//	@Router			/users/me [patch]
func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload UpdateMeRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.UpdateMe(r.Context(), claims.UserID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func userErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrNoFieldsToUpdate):
		return http.StatusBadRequest
	case errors.Is(err, ErrUsernameTaken), errors.Is(err, ErrEmailTaken):
		return http.StatusConflict
	case errors.Is(err, ErrSuspendedUser):
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

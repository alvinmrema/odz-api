package tipsters

import (
	"net/http"
	"strconv"

	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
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

// Tipsters godoc
//
//	@Summary		List public tipsters
//	@Description	It returns active tipsters for marketplace discovery
//	@Tags			Tipsters
//	@Produce		json
//	@Param			q				query		string	false	"Search by display name, bio, or category"
//	@Param			category_slug	query		string	false	"Filter by category slug"
//	@Param			verified		query		bool	false	"Filter by verification badge"
//	@Param			limit			query		int		false	"Number of tipsters to return"
//	@Param			offset			query		int		false	"Number of tipsters to skip"
//	@Success		200				{object}	tipsters.PublicProfileListEnvelope
//	@Router			/tipsters [get]
func (h *Handler) ListPublic(w http.ResponseWriter, r *http.Request) {
	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	verified, err := parseOptionalBool(r.URL.Query().Get("verified"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListPublic(r.Context(), PublicListQuery{
		Q:            r.URL.Query().Get("q"),
		CategorySlug: r.URL.Query().Get("category_slug"),
		Verified:     verified,
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		Get public tipster profile
//	@Description	It returns one active tipster profile for marketplace discovery
//	@Tags			Tipsters
//	@Produce		json
//	@Param			userID	path		string	true	"Tipster user ID"
//	@Success		200		{object}	tipsters.PublicProfileEnvelope
//	@Router			/tipsters/{userID} [get]
func (h *Handler) GetPublicByUserID(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetPublicByUserID(r.Context(), userID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		Get current tipster profile
//	@Description	It returns the authenticated active tipster profile
//	@Tags			Tipsters
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	tipsters.ProfileEnvelope
//	@Router			/tipsters/me [get]
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetMe(r.Context(), profile.UserID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		Get current tipster earnings summary
//	@Description	It returns the authenticated active tipster's earnings balance summary
//	@Tags			Tipsters
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	tipsters.EarningSummaryEnvelope
//	@Router			/tipsters/me/earnings [get]
func (h *Handler) GetMyEarningSummary(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetMyEarningSummary(r.Context(), profile.UserID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		List current tipster earnings
//	@Description	It returns immutable earning ledger entries for the authenticated active tipster
//	@Tags			Tipsters
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			limit	query		int	false	"Number of earnings to return"
//	@Param			offset	query		int	false	"Number of earnings to skip"
//	@Success		200		{object}	tipsters.EarningListEnvelope
//	@Router			/tipsters/me/earnings/entries [get]
func (h *Handler) ListMyEarnings(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListMyEarnings(r.Context(), profile.UserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		List current tipster payouts
//	@Description	It returns payout batches for the authenticated active tipster
//	@Tags			Tipsters
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			limit	query		int	false	"Number of payouts to return"
//	@Param			offset	query		int	false	"Number of payouts to skip"
//	@Success		200		{object}	tipsters.PayoutListEnvelope
//	@Router			/tipsters/me/payouts [get]
func (h *Handler) ListMyPayouts(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListMyPayouts(r.Context(), profile.UserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		Update current tipster profile
//	@Description	It updates the authenticated active tipster's editable profile fields
//	@Tags			Tipsters
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			payload	body		tipsters.UpdateMeRequest	true	"Tipster profile update payload"
//	@Success		200		{object}	tipsters.ProfileEnvelope
//	@Router			/tipsters/me [patch]
func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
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

	response, err := h.service.UpdateMe(r.Context(), profile.UserID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Tipsters godoc
//
//	@Summary		Step down as a tipster
//	@Description	It revokes the authenticated tipster's publishing capability while keeping the underlying user account
//	@Tags			Tipsters
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	tipsters.ProfileEnvelope
//	@Router			/tipsters/me/step-down [post]
func (h *Handler) StepDown(w http.ResponseWriter, r *http.Request) {
	profile, err := ProfileFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.StepDown(r.Context(), profile.UserID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func parseOptionalNonNegativeInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, ErrInvalidPagination
	}
	return parsed, nil
}

func parseOptionalBool(value string) (*bool, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, ErrInvalidFilter
	}
	return &parsed, nil
}

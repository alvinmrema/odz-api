package admintipsters

import (
	"net/http"
	"strconv"

	adminauth "github.com/alvinmrema/odz-api/internal/features/admin/auth"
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

// Admin Tipsters godoc
//
//	@Summary		List tipsters
//	@Description	It returns tipster profiles for internal admin operations
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q		query		string	false	"Search by display name, category, username, phone, or email"
//	@Param			status	query		string	false	"Filter by status"
//	@Param			limit	query		int		false	"Number of tipsters to return"
//	@Param			offset	query		int		false	"Number of tipsters to skip"
//	@Success		200		{object}	admintipsters.TipsterListEnvelope
//	@Router			/tipsters [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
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

	response, err := h.service.List(
		r.Context(),
		r.URL.Query().Get("q"),
		r.URL.Query().Get("status"),
		limit,
		offset,
	)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Issue tipster profile
//	@Description	It creates an issued tipster profile for an existing user
//	@Tags			Admin Tipsters
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			payload	body		admintipsters.CreateTipsterRequest	true	"Tipster issuance payload"
//	@Success		200		{object}	admintipsters.TipsterEnvelope
//	@Router			/tipsters [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload CreateTipsterRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Create(r.Context(), claims.AdminID, payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Get tipster profile
//	@Description	It returns a single tipster profile for admin operations
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"User ID"
//	@Success		200		{object}	admintipsters.TipsterEnvelope
//	@Router			/tipsters/{userID} [get]
func (h *Handler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetByUserID(r.Context(), userID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Get tipster earnings summary
//	@Description	It returns internal earning balance totals for one tipster
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"Tipster user ID"
//	@Success		200		{object}	admintipsters.EarningSummaryEnvelope
//	@Router			/tipsters/{userID}/earnings [get]
func (h *Handler) GetEarningSummary(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetEarningSummary(r.Context(), userID)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		List tipster earnings
//	@Description	It returns immutable earning ledger entries for one tipster
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"Tipster user ID"
//	@Param			limit	query		int		false	"Number of earnings to return"
//	@Param			offset	query		int		false	"Number of earnings to skip"
//	@Success		200		{object}	admintipsters.EarningListEnvelope
//	@Router			/tipsters/{userID}/earnings/entries [get]
func (h *Handler) ListEarnings(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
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

	response, err := h.service.ListEarnings(r.Context(), userID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Create tipster payout
//	@Description	It groups all available earnings for a tipster into a pending payout batch
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"Tipster user ID"
//	@Success		200		{object}	admintipsters.PayoutEnvelope
//	@Router			/tipsters/{userID}/payouts [post]
func (h *Handler) CreatePayout(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.CreatePayout(r.Context(), claims.AdminID, userID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		List tipster payouts
//	@Description	It returns payout batches for one tipster
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"Tipster user ID"
//	@Param			limit	query		int		false	"Number of payouts to return"
//	@Param			offset	query		int		false	"Number of payouts to skip"
//	@Success		200		{object}	admintipsters.PayoutListEnvelope
//	@Router			/tipsters/{userID}/payouts [get]
func (h *Handler) ListPayouts(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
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

	response, err := h.service.ListPayouts(r.Context(), userID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Mark tipster payout paid
//	@Description	It manually marks a pending payout as paid and moves its earnings to paid
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			payoutID	path		string	true	"Payout ID"
//	@Success		200			{object}	admintipsters.PayoutEnvelope
//	@Router			/tipster-payouts/{payoutID}/paid [post]
func (h *Handler) MarkPayoutPaid(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	payoutID, err := uuid.Parse(chi.URLParam(r, "payoutID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrPayoutNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.MarkPayoutPaid(r.Context(), claims.AdminID, payoutID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Cancel tipster payout
//	@Description	It cancels a pending payout and returns its earnings to available
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			payoutID	path		string	true	"Payout ID"
//	@Success		200			{object}	admintipsters.PayoutEnvelope
//	@Router			/tipster-payouts/{payoutID}/cancel [post]
func (h *Handler) CancelPayout(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}
	payoutID, err := uuid.Parse(chi.URLParam(r, "payoutID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrPayoutNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.CancelPayout(r.Context(), claims.AdminID, payoutID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Update tipster status
//	@Description	It updates the status of an issued tipster profile
//	@Tags			Admin Tipsters
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string									true	"User ID"
//	@Param			payload	body		admintipsters.UpdateTipsterStatusRequest	true	"Tipster status payload"
//	@Success		200		{object}	admintipsters.TipsterEnvelope
//	@Router			/tipsters/{userID}/status [patch]
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
		return
	}

	var payload UpdateTipsterStatusRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.UpdateStatus(r.Context(), claims.AdminID, userID, payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Tipsters godoc
//
//	@Summary		Revoke tipster profile
//	@Description	It revokes tipster capability without deleting the underlying user account
//	@Tags			Admin Tipsters
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"User ID"
//	@Success		200		{object}	admintipsters.TipsterEnvelope
//	@Router			/tipsters/{userID} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrUserNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.Revoke(r.Context(), claims.AdminID, userID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, tipsterErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func tipsterErrorStatus(err error) int {
	switch err {
	case ErrNotFound, ErrUserNotFound, ErrPayoutNotFound:
		return http.StatusNotFound
	case ErrTipsterAlreadyExists, ErrDisplayNameTaken, ErrPayoutNotPending:
		return http.StatusConflict
	case ErrNoAvailableEarnings:
		return http.StatusUnprocessableEntity
	case ErrEmailNotVerified, ErrUserSuspended:
		return http.StatusForbidden
	case ErrInvalidPagination:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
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

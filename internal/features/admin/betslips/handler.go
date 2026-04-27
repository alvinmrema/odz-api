package adminbetslips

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

// Admin Betslips godoc
//
//	@Summary		List betslips
//	@Description	It returns betslips for internal admin settlement operations
//	@Tags			Admin Betslips
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q				query		string	false	"Search by title, description, tipster, or bookmaker"
//	@Param			status			query		string	false	"Filter by betslip status"
//	@Param			result_status	query		string	false	"Filter by result status"
//	@Param			limit			query		int		false	"Number of betslips to return"
//	@Param			offset			query		int		false	"Number of betslips to skip"
//	@Success		200				{object}	adminbetslips.BetslipListEnvelope
//	@Router			/betslips [get]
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
		r.URL.Query().Get("result_status"),
		limit,
		offset,
	)
	if err != nil {
		h.base.ErrorJSON(w, err, adminBetslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Betslips godoc
//
//	@Summary		Get betslip
//	@Description	It returns one betslip with its settlement details for admin operations
//	@Tags			Admin Betslips
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	adminbetslips.BetslipEnvelope
//	@Router			/betslips/{betslipID} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetByID(r.Context(), betslipID)
	if err != nil {
		h.base.ErrorJSON(w, err, adminBetslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Betslips godoc
//
//	@Summary		Settle betslip leg
//	@Description	It settles a single betslip leg and derives the parent betslip result automatically
//	@Tags			Admin Betslips
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			betslipID	path		string							true	"Betslip ID"
//	@Param			legID		path		string							true	"Leg ID"
//	@Param			payload		body		adminbetslips.SettleLegRequest	true	"Leg settlement payload"
//	@Success		200			{object}	adminbetslips.BetslipEnvelope
//	@Router			/betslips/{betslipID}/legs/{legID}/settlement [patch]
func (h *Handler) SettleLeg(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}
	legID, err := uuid.Parse(chi.URLParam(r, "legID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrLegNotFound, http.StatusNotFound)
		return
	}

	var payload SettleLegRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.SettleLeg(r.Context(), claims.AdminID, betslipID, legID, payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, adminBetslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func adminBetslipErrorStatus(err error) int {
	switch err {
	case ErrNotFound, ErrLegNotFound:
		return http.StatusNotFound
	case ErrInvalidPagination, ErrInvalidFilter:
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

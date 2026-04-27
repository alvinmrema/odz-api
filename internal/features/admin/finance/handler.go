package adminfinance

import (
	"errors"
	"net/http"
	"strconv"
	"time"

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

// Admin Finance godoc
//
//	@Summary		Get finance summary
//	@Description	It returns platform-wide financial reporting totals for admin operations
//	@Tags			Admin Finance
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			from	query		string	false	"Start timestamp in RFC3339 format"
//	@Param			to		query		string	false	"End timestamp in RFC3339 format"
//	@Success		200		{object}	adminfinance.SummaryEnvelope
//	@Router			/finance/summary [get]
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	filter, err := dateRangeFilterFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.GetSummary(r.Context(), filter)
	if err != nil {
		h.base.ErrorJSON(w, err, financeErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Finance godoc
//
//	@Summary		List top earning tipsters
//	@Description	It returns tipsters ranked by tipster earnings for admin finance reporting
//	@Tags			Admin Finance
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			from	query		string	false	"Start timestamp in RFC3339 format"
//	@Param			to		query		string	false	"End timestamp in RFC3339 format"
//	@Param			limit	query		int		false	"Number of tipsters to return"
//	@Success		200		{object}	adminfinance.TopTipstersEnvelope
//	@Router			/finance/top-tipsters [get]
func (h *Handler) ListTopTipsters(w http.ResponseWriter, r *http.Request) {
	dateRange, err := dateRangeFilterFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListTopTipsters(r.Context(), TopTipstersFilter{
		DateRangeFilter: dateRange,
		Limit:           limit,
	})
	if err != nil {
		h.base.ErrorJSON(w, err, financeErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func dateRangeFilterFromQuery(r *http.Request) (DateRangeFilter, error) {
	from, err := parseOptionalTime(r.URL.Query().Get("from"))
	if err != nil {
		return DateRangeFilter{}, err
	}
	to, err := parseOptionalTime(r.URL.Query().Get("to"))
	if err != nil {
		return DateRangeFilter{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return DateRangeFilter{}, ErrInvalidFilter
	}
	return DateRangeFilter{From: from, To: to}, nil
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, ErrInvalidFilter
	}
	return &parsed, nil
}

func parseOptionalNonNegativeInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, ErrInvalidFilter
	}
	return parsed, nil
}

func financeErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrInvalidFilter):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

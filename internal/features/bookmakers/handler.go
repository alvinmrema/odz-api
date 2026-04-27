package bookmakers

import (
	"net/http"
	"strconv"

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

// Bookmakers godoc
//
//	@Summary		List active bookmakers
//	@Description	It returns the active bookmaker catalog for marketplace use
//	@Tags			Bookmakers
//	@Produce		json
//	@Param			q		query		string	false	"Search by bookmaker name or code"
//	@Param			limit	query		int		false	"Number of bookmakers to return"
//	@Param			offset	query		int		false	"Number of bookmakers to skip"
//	@Success		200	{object}	bookmakers.BookmakerListEnvelope
//	@Router			/bookmakers [get]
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

	response, err := h.service.ListActive(r.Context(), r.URL.Query().Get("q"), limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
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

package adminbookmakers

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

// Admin Bookmakers godoc
//
//	@Summary		List bookmakers
//	@Description	It returns bookmakers for internal admin operations
//	@Tags			Admin Bookmakers
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q			query		string	false	"Search by name or code"
//	@Param			is_active	query		boolean	false	"Filter by active status"
//	@Param			limit		query		int		false	"Number of bookmakers to return"
//	@Param			offset		query		int		false	"Number of bookmakers to skip"
//	@Success		200			{object}	adminbookmakers.BookmakerListEnvelope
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

	isActive, err := parseOptionalBool(r.URL.Query().Get("is_active"))
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.List(r.Context(), r.URL.Query().Get("q"), isActive, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Bookmakers godoc
//
//	@Summary		Create bookmaker
//	@Description	It creates a bookmaker in the internal catalog
//	@Tags			Admin Bookmakers
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			payload	body		adminbookmakers.CreateBookmakerRequest	true	"Create bookmaker payload"
//	@Success		200		{object}	adminbookmakers.BookmakerEnvelope
//	@Router			/bookmakers [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload CreateBookmakerRequest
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
		h.base.ErrorJSON(w, err, bookmakerErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Bookmakers godoc
//
//	@Summary		Get bookmaker
//	@Description	It returns a single bookmaker for admin operations
//	@Tags			Admin Bookmakers
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			bookmakerID	path		string	true	"Bookmaker ID"
//	@Success		200			{object}	adminbookmakers.BookmakerEnvelope
//	@Router			/bookmakers/{bookmakerID} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	bookmakerID, err := uuid.Parse(chi.URLParam(r, "bookmakerID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetByID(r.Context(), bookmakerID)
	if err != nil {
		h.base.ErrorJSON(w, err, bookmakerErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Bookmakers godoc
//
//	@Summary		Update bookmaker
//	@Description	It updates a bookmaker in the internal catalog
//	@Tags			Admin Bookmakers
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			bookmakerID	path		string								true	"Bookmaker ID"
//	@Param			payload		body		adminbookmakers.UpdateBookmakerRequest	true	"Update bookmaker payload"
//	@Success		200			{object}	adminbookmakers.BookmakerEnvelope
//	@Router			/bookmakers/{bookmakerID} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	bookmakerID, err := uuid.Parse(chi.URLParam(r, "bookmakerID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	var payload UpdateBookmakerRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Update(r.Context(), claims.AdminID, bookmakerID, payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, bookmakerErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Bookmakers godoc
//
//	@Summary		Delete bookmaker
//	@Description	It deletes a bookmaker from the internal catalog
//	@Tags			Admin Bookmakers
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			bookmakerID	path		string	true	"Bookmaker ID"
//	@Success		200			{object}	adminbookmakers.MessageEnvelope
//	@Router			/bookmakers/{bookmakerID} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	bookmakerID, err := uuid.Parse(chi.URLParam(r, "bookmakerID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	if err := h.service.Delete(r.Context(), claims.AdminID, bookmakerID, r.UserAgent(), r.RemoteAddr); err != nil {
		h.base.ErrorJSON(w, err, bookmakerErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "Bookmaker deleted successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func bookmakerErrorStatus(err error) int {
	switch err {
	case ErrNotFound:
		return http.StatusNotFound
	case ErrNoFieldsToUpdate, ErrInvalidPagination:
		return http.StatusBadRequest
	case ErrNameTaken, ErrCodeTaken:
		return http.StatusConflict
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

func parseOptionalBool(value string) (*bool, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return nil, ErrInvalidPagination
	}

	return &parsed, nil
}

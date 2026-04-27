package adminusers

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

// Admin Users godoc
//
//	@Summary		List users
//	@Description	It returns public product users for internal admin operations
//	@Tags			Admin Users
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q		query		string	false	"Search by username, phone, or email"
//	@Param			status	query		string	false	"Filter by status"
//	@Param			limit	query		int		false	"Number of users to return"
//	@Param			offset	query		int		false	"Number of users to skip"
//	@Success		200		{object}	adminusers.UserListEnvelope
//	@Router			/users [get]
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

// Admin Users godoc
//
//	@Summary		Create user
//	@Description	It creates a public product user account for internal admin operations
//	@Tags			Admin Users
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			payload	body		adminusers.CreateUserRequest	true	"Create user payload"
//	@Success		200		{object}	adminusers.UserEnvelope
//	@Router			/users [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	var payload CreateUserRequest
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
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Users godoc
//
//	@Summary		Get user
//	@Description	It returns a single public product user for admin operations
//	@Tags			Admin Users
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"User ID"
//	@Success		200		{object}	adminusers.UserEnvelope
//	@Router			/users/{userID} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Users godoc
//
//	@Summary		Update user
//	@Description	It updates a public product user for internal admin operations
//	@Tags			Admin Users
//	@Accept			json
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string							true	"User ID"
//	@Param			payload	body		adminusers.UpdateUserRequest	true	"Update user payload"
//	@Success		200		{object}	adminusers.UserEnvelope
//	@Router			/users/{userID} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	var payload UpdateUserRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Update(r.Context(), claims.AdminID, userID, payload, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Users godoc
//
//	@Summary		Delete user
//	@Description	It deletes a public product user for internal admin operations
//	@Tags			Admin Users
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			userID	path		string	true	"User ID"
//	@Success		200		{object}	adminusers.MessageEnvelope
//	@Router			/users/{userID} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	userID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	if err := h.service.Delete(r.Context(), claims.AdminID, userID, r.UserAgent(), r.RemoteAddr); err != nil {
		h.base.ErrorJSON(w, err, userErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "User deleted successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func userErrorStatus(err error) int {
	switch err {
	case ErrNotFound:
		return http.StatusNotFound
	case ErrNoFieldsToUpdate:
		return http.StatusBadRequest
	case ErrUsernameTaken, ErrEmailTaken, ErrPhoneTaken:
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

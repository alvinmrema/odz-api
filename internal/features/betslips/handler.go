package betslips

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	base                 *httpbase.Base
	service              *Service
	requireActiveTipster func(http.Handler) http.Handler
	authenticateToken    func(token string) (*auth.AccessTokenClaims, error)
}

func NewHandler(base *httpbase.Base, service *Service, requireActiveTipster func(http.Handler) http.Handler, authenticateToken func(token string) (*auth.AccessTokenClaims, error)) *Handler {
	return &Handler{
		base:                 base,
		service:              service,
		requireActiveTipster: requireActiveTipster,
		authenticateToken:    authenticateToken,
	}
}

// Betslips godoc
//
//	@Summary		List published betslips
//	@Description	It returns published, non-expired betslips for public discovery
//	@Tags			Betslips
//	@Produce		json
//	@Param			q				query		string	false	"Search by title or description"
//	@Param			bookmaker_id	query		string	false	"Filter by bookmaker ID"
//	@Param			tipster_user_id	query		string	false	"Filter by tipster user ID"
//	@Param			sport			query		string	false	"Filter by sport"
//	@Param			risk_level		query		string	false	"Filter by risk level"
//	@Param			limit			query		int		false	"Number of betslips to return"
//	@Param			offset			query		int		false	"Number of betslips to skip"
//	@Success		200				{object}	betslips.DiscoveryListEnvelope
//	@Router			/betslips [get]
func (h *Handler) ListPublished(w http.ResponseWriter, r *http.Request) {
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

	response, err := h.service.ListPublished(r.Context(), DiscoveryQuery{
		Q:             r.URL.Query().Get("q"),
		BookmakerID:   r.URL.Query().Get("bookmaker_id"),
		TipsterUserID: r.URL.Query().Get("tipster_user_id"),
		Sport:         r.URL.Query().Get("sport"),
		RiskLevel:     r.URL.Query().Get("risk_level"),
		Limit:         limit,
		Offset:        offset,
	})
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Get published betslip
//	@Description	It returns one published betslip. Full details are visible only when the betslip is expired or has been purchased by the authenticated viewer.
//	@Tags			Betslips
//	@Produce		json
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	betslips.DiscoveryEnvelope
//	@Router			/betslips/published/{betslipID} [get]
func (h *Handler) GetPublishedByID(w http.ResponseWriter, r *http.Request) {
	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	viewerUserID, err := h.optionalAuthenticatedUserID(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	response, err := h.service.GetPublishedByID(r.Context(), betslipID, viewerUserID)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Create draft betslip
//	@Description	It creates a draft betslip for the authenticated active tipster
//	@Tags			Betslips
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			payload	body		betslips.CreateBetslipRequest	true	"Create betslip payload"
//	@Success		200		{object}	betslips.BetslipEnvelope
//	@Router			/betslips [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return
	}

	var payload CreateBetslipRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Create(r.Context(), userID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Get own betslip
//	@Description	It returns one betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return
	}

	response, err := h.service.GetByID(r.Context(), userID, betslipID)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Update draft betslip
//	@Description	It updates a draft betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string							true	"Betslip ID"
//	@Param			payload		body		betslips.UpdateBetslipRequest	true	"Update betslip payload"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return
	}

	var payload UpdateBetslipRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Update(r.Context(), userID, betslipID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Delete draft betslip
//	@Description	It deletes a draft betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	betslips.MessageEnvelope
//	@Router			/betslips/{betslipID} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), userID, betslipID); err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: MessageResponse{Message: "Betslip deleted successfully"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Add betslip leg
//	@Description	It adds a leg to a draft betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string						true	"Betslip ID"
//	@Param			payload		body		betslips.CreateLegRequest	true	"Create leg payload"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID}/legs [post]
func (h *Handler) AddLeg(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return
	}

	var payload CreateLegRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.AddLeg(r.Context(), userID, betslipID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Update betslip leg
//	@Description	It updates a leg in a draft betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string						true	"Betslip ID"
//	@Param			legID		path		string						true	"Leg ID"
//	@Param			payload		body		betslips.UpdateLegRequest	true	"Update leg payload"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID}/legs/{legID} [patch]
func (h *Handler) UpdateLeg(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, legID, ok := h.userBetslipAndLegID(w, r)
	if !ok {
		return
	}

	var payload UpdateLegRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.UpdateLeg(r.Context(), userID, betslipID, legID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Delete betslip leg
//	@Description	It deletes a leg from a draft betslip owned by the authenticated active tipster
//	@Tags			Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Param			legID		path		string	true	"Leg ID"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID}/legs/{legID} [delete]
func (h *Handler) DeleteLeg(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, legID, ok := h.userBetslipAndLegID(w, r)
	if !ok {
		return
	}

	response, err := h.service.DeleteLeg(r.Context(), userID, betslipID, legID)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Betslips godoc
//
//	@Summary		Publish betslip
//	@Description	It publishes a draft betslip when it has at least one leg, a valid bookmaker, and a future expiry
//	@Tags			Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	betslips.BetslipEnvelope
//	@Router			/betslips/{betslipID}/publish [post]
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return
	}

	response, err := h.service.Publish(r.Context(), userID, betslipID)
	if err != nil {
		h.base.ErrorJSON(w, err, betslipErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func (h *Handler) userAndBetslipID(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		h.base.ErrorJSON(w, authErrorFromContext(r), http.StatusUnauthorized)
		return uuid.UUID{}, uuid.UUID{}, false
	}

	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return uuid.UUID{}, uuid.UUID{}, false
	}

	return userID, betslipID, true
}

func (h *Handler) userBetslipAndLegID(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, uuid.UUID, bool) {
	userID, betslipID, ok := h.userAndBetslipID(w, r)
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, uuid.UUID{}, false
	}

	legID, err := uuid.Parse(chi.URLParam(r, "legID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrLegNotFound, http.StatusNotFound)
		return uuid.UUID{}, uuid.UUID{}, uuid.UUID{}, false
	}

	return userID, betslipID, legID, true
}

func authenticatedUserID(r *http.Request) (uuid.UUID, bool) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		return uuid.UUID{}, false
	}
	return claims.UserID, true
}

func authErrorFromContext(r *http.Request) error {
	_, err := auth.AuthenticatedClaimsFromContext(r.Context())
	return err
}

func (h *Handler) optionalAuthenticatedUserID(r *http.Request) (*uuid.UUID, error) {
	if h.authenticateToken == nil {
		return nil, nil
	}

	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return nil, nil
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return nil, auth.ErrInvalidAccessToken
	}

	claims, err := h.authenticateToken(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, err
	}

	userID := claims.UserID
	return &userID, nil
}

func betslipErrorStatus(err error) int {
	switch err {
	case ErrNotFound, ErrLegNotFound, ErrBookmakerNotFound:
		return http.StatusNotFound
	case ErrNoFieldsToUpdate, ErrNoLegFieldsToUpdate:
		return http.StatusBadRequest
	case ErrInvalidTimeFormat, ErrInvalidFilter, ErrInvalidPagination:
		return http.StatusBadRequest
	case ErrInactiveBookmaker, ErrCannotPublishWithoutLegs, ErrCannotPublishExpired, ErrNotDraft:
		return http.StatusForbidden
	case ErrLegPositionTaken:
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

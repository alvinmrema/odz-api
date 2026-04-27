package purchases

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/alvinmrema/odz-api/internal/features/auth"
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

// Payment Callbacks godoc
//
//	@Summary		Handle Tembo payment callback
//	@Description	It receives TemboPlus payment callbacks and finalizes purchase requests
//	@Tags			Payment Callbacks
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		purchases.TemboWebhookEnvelope	true	"Tembo webhook payload"
//	@Success		200		{object}	httpbase.JSONResponse
//	@Router			/payment-callbacks/tembo [post]
func (h *Handler) HandleTemboWebhook(w http.ResponseWriter, r *http.Request) {
	var payload TemboWebhookEnvelope
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	if err := h.service.HandleTemboWebhook(r.Context(), payload); err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: map[string]string{"message": "Webhook processed"}}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchase Requests godoc
//
//	@Summary		Create purchase request
//	@Description	It creates a payment intent for a published, non-expired betslip
//	@Tags			Purchase Requests
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string									true	"Betslip ID"
//	@Param			payload		body		purchases.CreatePurchaseRequestRequest	true	"Purchase request payload"
//	@Success		200			{object}	purchases.PurchaseRequestEnvelope
//	@Router			/betslips/{betslipID}/purchase-requests [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrBetslipNotAvailable, http.StatusNotFound)
		return
	}

	var payload CreatePurchaseRequestRequest
	if err := h.base.ReadJSON(w, r, &payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}
	if err := h.base.Validator.Struct(payload); err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.Create(r.Context(), claims.UserID, betslipID, payload)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchase Requests godoc
//
//	@Summary		List purchase requests
//	@Description	It returns the authenticated user's purchase requests
//	@Tags			Purchase Requests
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			status	query		string	false	"Filter by purchase request status"
//	@Param			limit	query		int		false	"Number of purchase requests to return"
//	@Param			offset	query		int		false	"Number of purchase requests to skip"
//	@Success		200		{object}	purchases.PurchaseRequestListEnvelope
//	@Router			/purchase-requests [get]
func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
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

	response, err := h.service.ListMine(r.Context(), claims.UserID, r.URL.Query().Get("status"), limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchases godoc
//
//	@Summary		List purchases
//	@Description	It returns the authenticated user's successful betslip purchases
//	@Tags			Purchases
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			limit	query		int	false	"Number of purchases to return"
//	@Param			offset	query		int	false	"Number of purchases to skip"
//	@Success		200		{object}	purchases.PurchaseListEnvelope
//	@Router			/purchases [get]
func (h *Handler) ListPurchases(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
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

	response, err := h.service.ListPurchases(r.Context(), claims.UserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchased Betslips godoc
//
//	@Summary		List purchased betslips
//	@Description	It returns the authenticated user's unlocked betslips in a content-first format
//	@Tags			Purchased Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			limit	query		int	false	"Number of purchased betslips to return"
//	@Param			offset	query		int	false	"Number of purchased betslips to skip"
//	@Success		200		{object}	purchases.PurchasedBetslipListEnvelope
//	@Router			/purchased-betslips [get]
func (h *Handler) ListPurchasedBetslips(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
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

	response, err := h.service.ListPurchasedBetslips(r.Context(), claims.UserID, limit, offset)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchased Betslips godoc
//
//	@Summary		Get purchased betslip
//	@Description	It returns one unlocked betslip owned by the authenticated user
//	@Tags			Purchased Betslips
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			betslipID	path		string	true	"Betslip ID"
//	@Success		200			{object}	purchases.PurchasedBetslipEnvelope
//	@Router			/purchased-betslips/{betslipID} [get]
func (h *Handler) GetPurchasedBetslipByID(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	betslipID, err := uuid.Parse(chi.URLParam(r, "betslipID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetPurchasedBetslipByID(r.Context(), claims.UserID, betslipID)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchases godoc
//
//	@Summary		Get purchase
//	@Description	It returns one successful betslip purchase owned by the authenticated user
//	@Tags			Purchases
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			purchaseID	path		string	true	"Purchase ID"
//	@Success		200			{object}	purchases.PurchaseEnvelope
//	@Router			/purchases/{purchaseID} [get]
func (h *Handler) GetPurchaseByID(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	purchaseID, err := uuid.Parse(chi.URLParam(r, "purchaseID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetPurchaseByID(r.Context(), claims.UserID, purchaseID)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Purchase Requests godoc
//
//	@Summary		Get purchase request
//	@Description	It returns one purchase request owned by the authenticated user
//	@Tags			Purchase Requests
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			purchaseRequestID	path		string	true	"Purchase request ID"
//	@Success		200					{object}	purchases.PurchaseRequestEnvelope
//	@Router			/purchase-requests/{purchaseRequestID} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	purchaseRequestID, err := uuid.Parse(chi.URLParam(r, "purchaseRequestID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetByID(r.Context(), claims.UserID, purchaseRequestID)
	if err != nil {
		h.base.ErrorJSON(w, err, purchaseErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func purchaseErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrBetslipNotAvailable):
		return http.StatusNotFound
	case errors.Is(err, ErrBetslipExpired), errors.Is(err, ErrSuspendedUser):
		return http.StatusForbidden
	case errors.Is(err, ErrAlreadyPurchased):
		return http.StatusConflict
	case errors.Is(err, ErrInvalidWebhookPayload), errors.Is(err, ErrInvalidWebhookSignature):
		return http.StatusBadRequest
	case errors.Is(err, ErrInvalidPagination), errors.Is(err, ErrInvalidFilter):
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

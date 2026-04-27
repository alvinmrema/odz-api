package adminpayments

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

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

// Admin Payment Requests godoc
//
//	@Summary		List purchase requests
//	@Description	It returns payment request records for admin operations
//	@Tags			Admin Payments
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q					query		string	false	"Search username, phone, email, betslip title, provider reference, or provider transaction ID"
//	@Param			status				query		string	false	"Filter by request status"
//	@Param			user_id				query		string	false	"Filter by user ID"
//	@Param			betslip_id			query		string	false	"Filter by betslip ID"
//	@Param			provider_reference	query		string	false	"Filter by exact provider reference"
//	@Param			requested_from		query		string	false	"Filter requested_at from RFC3339 timestamp"
//	@Param			requested_to		query		string	false	"Filter requested_at to RFC3339 timestamp"
//	@Param			limit				query		int		false	"Number of records to return"
//	@Param			offset				query		int		false	"Number of records to skip"
//	@Success		200					{object}	adminpayments.PurchaseRequestListEnvelope
//	@Router			/purchase-requests [get]
func (h *Handler) ListPurchaseRequests(w http.ResponseWriter, r *http.Request) {
	filter, err := purchaseRequestFilterFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListPurchaseRequests(r.Context(), filter)
	if err != nil {
		h.base.ErrorJSON(w, err, paymentErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Payment Requests godoc
//
//	@Summary		Get purchase request
//	@Description	It returns one payment request with reconciliation details
//	@Tags			Admin Payments
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			purchaseRequestID	path		string	true	"Purchase request ID"
//	@Success		200					{object}	adminpayments.PurchaseRequestEnvelope
//	@Router			/purchase-requests/{purchaseRequestID} [get]
func (h *Handler) GetPurchaseRequestByID(w http.ResponseWriter, r *http.Request) {
	purchaseRequestID, err := uuid.Parse(chi.URLParam(r, "purchaseRequestID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetPurchaseRequestByID(r.Context(), purchaseRequestID)
	if err != nil {
		h.base.ErrorJSON(w, err, paymentErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Payment Requests godoc
//
//	@Summary		Reconcile purchase request
//	@Description	It manually asks the provider for the latest status of one payment request
//	@Tags			Admin Payments
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			purchaseRequestID	path		string	true	"Purchase request ID"
//	@Success		200					{object}	adminpayments.ReconciliationEnvelope
//	@Router			/purchase-requests/{purchaseRequestID}/reconcile [post]
func (h *Handler) ReconcilePurchaseRequest(w http.ResponseWriter, r *http.Request) {
	claims, err := adminauth.AuthenticatedClaimsFromContext(r.Context())
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusUnauthorized)
		return
	}

	purchaseRequestID, err := uuid.Parse(chi.URLParam(r, "purchaseRequestID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.ReconcilePurchaseRequest(r.Context(), claims.AdminID, purchaseRequestID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		h.base.ErrorJSON(w, err, paymentErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Purchases godoc
//
//	@Summary		List purchases
//	@Description	It returns successful betslip purchases for admin operations
//	@Tags			Admin Payments
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			q				query		string	false	"Search username, phone, email, or betslip title"
//	@Param			user_id			query		string	false	"Filter by user ID"
//	@Param			betslip_id		query		string	false	"Filter by betslip ID"
//	@Param			purchased_from	query		string	false	"Filter purchased_at from RFC3339 timestamp"
//	@Param			purchased_to	query		string	false	"Filter purchased_at to RFC3339 timestamp"
//	@Param			limit			query		int		false	"Number of records to return"
//	@Param			offset			query		int		false	"Number of records to skip"
//	@Success		200				{object}	adminpayments.PurchaseListEnvelope
//	@Router			/purchases [get]
func (h *Handler) ListPurchases(w http.ResponseWriter, r *http.Request) {
	filter, err := purchaseFilterFromQuery(r)
	if err != nil {
		h.base.ErrorJSON(w, err, http.StatusBadRequest)
		return
	}

	response, err := h.service.ListPurchases(r.Context(), filter)
	if err != nil {
		h.base.ErrorJSON(w, err, paymentErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

// Admin Purchases godoc
//
//	@Summary		Get purchase
//	@Description	It returns one successful purchase for admin operations
//	@Tags			Admin Payments
//	@Produce		json
//	@Security		AdminApiKeyAuth
//	@Param			purchaseID	path		string	true	"Purchase ID"
//	@Success		200			{object}	adminpayments.PurchaseEnvelope
//	@Router			/purchases/{purchaseID} [get]
func (h *Handler) GetPurchaseByID(w http.ResponseWriter, r *http.Request) {
	purchaseID, err := uuid.Parse(chi.URLParam(r, "purchaseID"))
	if err != nil {
		h.base.ErrorJSON(w, ErrNotFound, http.StatusNotFound)
		return
	}

	response, err := h.service.GetPurchaseByID(r.Context(), purchaseID)
	if err != nil {
		h.base.ErrorJSON(w, err, paymentErrorStatus(err))
		return
	}

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: response}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

func purchaseRequestFilterFromQuery(r *http.Request) (ListPurchaseRequestsFilter, error) {
	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}
	userID, err := parseOptionalUUID(r.URL.Query().Get("user_id"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}
	betslipID, err := parseOptionalUUID(r.URL.Query().Get("betslip_id"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}
	requestedFrom, err := parseOptionalTime(r.URL.Query().Get("requested_from"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}
	requestedTo, err := parseOptionalTime(r.URL.Query().Get("requested_to"))
	if err != nil {
		return ListPurchaseRequestsFilter{}, err
	}

	return ListPurchaseRequestsFilter{
		Query:             trimmedOptional(r.URL.Query().Get("q")),
		Status:            trimmedOptional(r.URL.Query().Get("status")),
		UserID:            userID,
		BetslipID:         betslipID,
		ProviderReference: trimmedOptional(r.URL.Query().Get("provider_reference")),
		RequestedFrom:     requestedFrom,
		RequestedTo:       requestedTo,
		Limit:             limit,
		Offset:            offset,
	}, nil
}

func purchaseFilterFromQuery(r *http.Request) (ListPurchasesFilter, error) {
	limit, err := parseOptionalNonNegativeInt(r.URL.Query().Get("limit"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}
	offset, err := parseOptionalNonNegativeInt(r.URL.Query().Get("offset"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}
	userID, err := parseOptionalUUID(r.URL.Query().Get("user_id"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}
	betslipID, err := parseOptionalUUID(r.URL.Query().Get("betslip_id"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}
	purchasedFrom, err := parseOptionalTime(r.URL.Query().Get("purchased_from"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}
	purchasedTo, err := parseOptionalTime(r.URL.Query().Get("purchased_to"))
	if err != nil {
		return ListPurchasesFilter{}, err
	}

	return ListPurchasesFilter{
		Query:         trimmedOptional(r.URL.Query().Get("q")),
		UserID:        userID,
		BetslipID:     betslipID,
		PurchasedFrom: purchasedFrom,
		PurchasedTo:   purchasedTo,
		Limit:         limit,
		Offset:        offset,
	}, nil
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

func parseOptionalUUID(value string) (*uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, ErrInvalidFilter
	}
	return &parsed, nil
}

func parseOptionalTime(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, ErrInvalidFilter
	}
	return &parsed, nil
}

func trimmedOptional(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func paymentErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInvalidPagination), errors.Is(err, ErrInvalidFilter):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

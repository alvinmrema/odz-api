package adminpayments

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/purchase-requests", h.ListPurchaseRequests)
		r.Post("/purchase-requests/{purchaseRequestID}/reconcile", h.ReconcilePurchaseRequest)
		r.Get("/purchase-requests/{purchaseRequestID}", h.GetPurchaseRequestByID)
		r.Get("/purchases", h.ListPurchases)
		r.Get("/purchases/{purchaseID}", h.GetPurchaseByID)
	})
}

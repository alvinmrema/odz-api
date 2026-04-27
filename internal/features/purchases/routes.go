package purchases

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Post("/payment-callbacks/tembo", h.HandleTemboWebhook)

	r.Group(func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Post("/betslips/{betslipID}/purchase-requests", h.Create)
		r.Get("/purchased-betslips", h.ListPurchasedBetslips)
		r.Get("/purchased-betslips/{betslipID}", h.GetPurchasedBetslipByID)
		r.Get("/purchases", h.ListPurchases)
		r.Get("/purchases/{purchaseID}", h.GetPurchaseByID)
		r.Get("/purchase-requests", h.ListMine)
		r.Get("/purchase-requests/{purchaseRequestID}", h.GetByID)
	})
}

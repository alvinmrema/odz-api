package admintipsters

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Group(func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Post("/tipster-payouts/{payoutID}/cancel", h.CancelPayout)
		r.Post("/tipster-payouts/{payoutID}/paid", h.MarkPayoutPaid)
	})
	r.Route("/tipsters", func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Get("/{userID}", h.GetByUserID)
		r.Get("/{userID}/earnings", h.GetEarningSummary)
		r.Get("/{userID}/earnings/entries", h.ListEarnings)
		r.Get("/{userID}/payouts", h.ListPayouts)
		r.Post("/{userID}/payouts", h.CreatePayout)
		r.Patch("/{userID}/status", h.UpdateStatus)
		r.Delete("/{userID}", h.Delete)
	})
}

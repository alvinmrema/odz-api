package tipsters

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/tipsters", func(r chi.Router) {
		r.Get("/", h.ListPublic)
		r.Group(func(r chi.Router) {
			r.Use(h.requireAccessToken)
			r.Use(RequireActiveTipster(h.base, h.service))
			r.Get("/me", h.GetMe)
			r.Get("/me/earnings", h.GetMyEarningSummary)
			r.Get("/me/earnings/entries", h.ListMyEarnings)
			r.Get("/me/payouts", h.ListMyPayouts)
			r.Patch("/me", h.UpdateMe)
			r.Post("/me/step-down", h.StepDown)
		})
		r.Get("/{userID}", h.GetPublicByUserID)
	})
}

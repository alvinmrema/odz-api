package adminfinance

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/finance", func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/summary", h.GetSummary)
		r.Get("/top-tipsters", h.ListTopTipsters)
	})
}

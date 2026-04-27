package adminbetslips

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/betslips", func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/", h.List)
		r.Get("/{betslipID}", h.GetByID)
		r.Patch("/{betslipID}/legs/{legID}/settlement", h.SettleLeg)
	})
}

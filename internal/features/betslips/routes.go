package betslips

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/betslips", func(r chi.Router) {
		r.Get("/", h.ListPublished)
		r.Get("/published/{betslipID}", h.GetPublishedByID)
		r.Group(func(r chi.Router) {
			r.Use(h.requireActiveTipster)
			r.Post("/", h.Create)
			r.Get("/{betslipID}", h.GetByID)
			r.Patch("/{betslipID}", h.Update)
			r.Delete("/{betslipID}", h.Delete)
			r.Post("/{betslipID}/legs", h.AddLeg)
			r.Patch("/{betslipID}/legs/{legID}", h.UpdateLeg)
			r.Delete("/{betslipID}/legs/{legID}", h.DeleteLeg)
			r.Post("/{betslipID}/publish", h.Publish)
		})
	})
}

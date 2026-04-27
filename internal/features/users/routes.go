package users

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(h.requireAccessToken)
			r.Get("/me", h.GetMe)
			r.Patch("/me", h.UpdateMe)
		})
	})
}

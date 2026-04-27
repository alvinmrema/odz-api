package adminusers

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Get("/{userID}", h.GetByID)
		r.Patch("/{userID}", h.Update)
		r.Delete("/{userID}", h.Delete)
	})
}

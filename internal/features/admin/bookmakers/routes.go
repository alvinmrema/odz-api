package adminbookmakers

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/bookmakers", func(r chi.Router) {
		r.Use(h.requireAccessToken)
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Get("/{bookmakerID}", h.GetByID)
		r.Patch("/{bookmakerID}", h.Update)
		r.Delete("/{bookmakerID}", h.Delete)
	})
}

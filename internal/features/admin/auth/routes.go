package adminauth

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", h.RequestLoginOTP)
		r.Post("/login/verify", h.VerifyLoginOTP)
		r.Post("/refresh", h.Refresh)
		r.Post("/logout", h.Logout)

		r.Group(func(r chi.Router) {
			r.Use(RequireAccessToken(h.base, h.service))
			r.Post("/logout-all", h.LogoutAll)
			r.Get("/me", h.Me)
		})
	})
}

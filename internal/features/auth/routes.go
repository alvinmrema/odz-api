package auth

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Post("/refresh", h.Refresh)
		r.Post("/logout", h.Logout)
		r.Group(func(r chi.Router) {
			r.Use(RequireAccessToken(h.base, h.service))
			r.Route("/email", func(r chi.Router) {
				r.Post("/request-verification", h.RequestEmailVerification)
				r.Post("/verify", h.VerifyEmail)
			})
			r.Post("/logout-all", h.LogoutAll)
			r.Get("/me", h.Me)
		})
		r.Route("/otp", func(r chi.Router) {
			r.Post("/request", h.RequestOTP)
			r.Post("/verify", h.VerifyOTP)
		})
	})
}

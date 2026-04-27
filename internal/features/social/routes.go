package social

import "github.com/go-chi/chi/v5"

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Route("/social", func(r chi.Router) {
		r.Get("/feed", h.ListFeed)
		r.Get("/tipsters/{tipsterUserID}/posts", h.ListTipsterPosts)
		r.Get("/posts/{postID}", h.GetPost)
		r.Get("/posts/{postID}/comments", h.ListComments)

		r.Group(func(r chi.Router) {
			r.Use(h.requireAccessToken)
			r.Get("/follows/me", h.ListFollowing)
			r.Post("/tipsters/{tipsterUserID}/follow", h.FollowTipster)
			r.Delete("/tipsters/{tipsterUserID}/follow", h.UnfollowTipster)
			r.Post("/posts/{postID}/comments", h.CreateComment)
			r.Post("/posts/{postID}/like", h.LikePost)
			r.Delete("/posts/{postID}/like", h.UnlikePost)
			r.Post("/comments/{commentID}/like", h.LikeComment)
			r.Delete("/comments/{commentID}/like", h.UnlikeComment)
		})

		r.Group(func(r chi.Router) {
			r.Use(h.requireActiveTipster)
			r.Post("/posts", h.CreatePost)
		})
	})
}

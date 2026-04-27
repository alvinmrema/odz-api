package routes

import (
	"net/http"
	"time"

	_ "github.com/alvinmrema/odz-api/docs"
	_ "github.com/alvinmrema/odz-api/docs/admin"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Options struct {
	Version         string
	Environment     string
	AdminRegistrars []Registrar
}

type Registrar func(r chi.Router)

func Mount(opts Options, registrars ...Registrar) http.Handler {
	_ = opts

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))
	if opts.Environment == "development" {
		r.Get("/admin/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/admin/swagger/doc.json"),
			httpSwagger.InstanceName("admin"),
		))
	}

	r.Route("/api/v1", func(r chi.Router) {
		for _, register := range registrars {
			register(r)
		}
	})

	if len(opts.AdminRegistrars) > 0 {
		r.Route("/admin/v1", func(r chi.Router) {
			for _, register := range opts.AdminRegistrars {
				register(r)
			}
		})
	}

	return r
}

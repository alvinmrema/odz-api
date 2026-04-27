package adminauth

import (
	"net/http"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func RequireAccessToken(base *httpbase.Base, service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			accessToken, err := bearerTokenFromRequest(r)
			if err != nil {
				base.ErrorJSON(w, err, http.StatusUnauthorized)
				return
			}

			claims, err := service.AuthenticateAccessToken(accessToken)
			if err != nil {
				base.ErrorJSON(w, err, authErrorStatus(err))
				return
			}

			next.ServeHTTP(w, r.WithContext(withAuthenticatedClaims(r.Context(), claims)))
		})
	}
}

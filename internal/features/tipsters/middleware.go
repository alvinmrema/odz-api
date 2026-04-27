package tipsters

import (
	"errors"
	"net/http"

	"github.com/alvinmrema/odz-api/internal/features/auth"
	"github.com/alvinmrema/odz-api/internal/httpbase"
)

func RequireActiveTipster(base *httpbase.Base, service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := auth.AuthenticatedClaimsFromContext(r.Context())
			if err != nil {
				base.ErrorJSON(w, err, http.StatusUnauthorized)
				return
			}

			profile, err := service.RequireActiveTipster(r.Context(), claims.UserID)
			if err != nil {
				base.ErrorJSON(w, err, tipsterErrorStatus(err))
				return
			}

			next.ServeHTTP(w, r.WithContext(withProfile(r.Context(), profile)))
		})
	}
}

func tipsterErrorStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInactiveTipster), errors.Is(err, ErrEmailNotVerified):
		return http.StatusForbidden
	case errors.Is(err, ErrNoFieldsToUpdate), errors.Is(err, ErrInvalidPagination), errors.Is(err, ErrInvalidFilter):
		return http.StatusBadRequest
	case errors.Is(err, ErrDisplayNameTaken):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

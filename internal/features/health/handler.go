package health

import (
	"net/http"

	"github.com/alvinmrema/odz-api/internal/httpbase"
)

type Handler struct {
	base    *httpbase.Base
	service *Service
}

func NewHandler(base *httpbase.Base, service *Service) *Handler {
	return &Handler{
		base:    base,
		service: service,
	}
}

// HealthCheck godoc
//
//	@Summary		Checks System's Healthy
//	@Description	It checks if the System is Healthy and API is running (Tests for Availability of the API)
//	@Tags			Operations
//	@Produce		json
//	@Success		200	{object}	httpbase.JSONResponse
//	@Router			/healthcheck [get]
func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	data := h.service.Check()

	if err := h.base.WriteJSON(w, http.StatusOK, httpbase.JSONResponse{Data: data}, nil); err != nil {
		h.base.ErrorJSON(w, err, http.StatusInternalServerError)
	}
}

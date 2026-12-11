package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service interface {
	GetDamageType(ctx context.Context, slug string) (*damagetypes.DamageType, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()
	router.Get("/{damage_type_slug}", h.getDetail)
	return router
}

func (h *Handler) getDetail(w http.ResponseWriter, r *http.Request) {
	const param = "damage_type_slug"
	slug := chi.URLParam(r, param)
	if err := shared.ValidateID(param, slug); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	detail, err := h.service.GetDamageType(r.Context(), slug)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, detail)
}

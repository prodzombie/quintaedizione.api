package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
)

type DetailService interface {
	GetDetail(ctx context.Context, slug string) (*spells.Spell, error)
}

type Handler struct {
	service DetailService
}

func NewHandler(service DetailService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()
	router.Get("/{spell_slug}", h.getDetail)
	return router
}

func (h *Handler) getDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "spell_slug")
	if err := shared.ValidateID("spell_slug", slug); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	detail, err := h.service.GetDetail(r.Context(), slug)
	if err != nil {
		shared.WriteError(w, err)
		return
	}
	shared.WriteJSON(w, http.StatusOK, detail.Detail())
}

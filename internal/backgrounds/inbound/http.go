package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service interface {
	Get(ctx context.Context, slug string) (*backgrounds.Background, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{background_slug}", h.get)
	return r
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "background_slug")
	if err := shared.ValidateID("background_slug", slug); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}
	detail, err := h.service.Get(r.Context(), slug)
	if err != nil {
		shared.WriteError(w, err)
		return
	}
	shared.WriteJSON(w, http.StatusOK, detail.Detail())
}

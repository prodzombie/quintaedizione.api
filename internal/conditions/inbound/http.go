package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/conditions"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service interface {
	GetCondition(ctx context.Context, slug string) (*conditions.Condition, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()
	router.Get("/{condition_slug}", h.getDetail)
	return router
}

func (h *Handler) getDetail(w http.ResponseWriter, r *http.Request) {
	const param = "condition_slug"
	slug := chi.URLParam(r, param)
	if err := shared.ValidateID(param, slug); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	detail, err := h.service.GetCondition(r.Context(), slug)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	var description any = detail.Paragraphs
	if detail.Text != nil {
		description = *detail.Text
	}
	shared.WriteJSON(w, http.StatusOK, struct {
		Slug        string `json:"slug"`
		Name        string `json:"name"`
		Description any    `json:"description"`
	}{
		Slug: detail.Slug, Name: detail.Name, Description: description,
	})
}

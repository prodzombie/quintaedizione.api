package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type DetailService interface {
	GetDetail(ctx context.Context, slug string) (*equipment.Equipment, error)
}

type Handler struct {
	service DetailService
}

func CategoryDetail(reader equipment.CategoryReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := chi.URLParam(r, "category_slug")
		if err := shared.ValidateID("category_slug", slug); err != nil {
			shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
			return
		}
		category, err := reader.GetCategory(r.Context(), slug)
		if err != nil {
			shared.WriteError(w, err)
			return
		}
		shared.WriteJSON(w, http.StatusOK, category)
	}
}

func NewHandler(service DetailService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	router := chi.NewRouter()
	router.Get("/{equipment_slug}", h.getDetail)
	return router
}

func (h *Handler) getDetail(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "equipment_slug")
	if err := shared.ValidateID("equipment_slug", slug); err != nil {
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

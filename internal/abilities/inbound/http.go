package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service interface {
	GetAbilityScore(ctx context.Context, slug string) (*abilities.Detail, error)
	GetSkill(ctx context.Context, slug string) (*abilities.Detail, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) AbilityScoreRoutes() chi.Router {
	return detailRoutes("ability_score_slug", h.service.GetAbilityScore)
}

func (h *Handler) SkillRoutes() chi.Router {
	return detailRoutes("skill_slug", h.service.GetSkill)
}

func detailRoutes(param string, get func(context.Context, string) (*abilities.Detail, error)) chi.Router {
	r := chi.NewRouter()
	r.Get("/{"+param+"}", func(w http.ResponseWriter, r *http.Request) {
		slug := chi.URLParam(r, param)
		if err := shared.ValidateID(param, slug); err != nil {
			shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
			return
		}
		detail, err := get(r.Context(), slug)
		if err != nil {
			shared.WriteError(w, err)
			return
		}
		shared.WriteJSON(w, http.StatusOK, detail)
	})
	return r
}

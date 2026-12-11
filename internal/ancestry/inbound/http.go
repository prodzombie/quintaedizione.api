package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service interface {
	GetRace(ctx context.Context, slug string) (*ancestry.Parent, error)
	GetSpecies(ctx context.Context, slug string) (*ancestry.Parent, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RaceRoutes() chi.Router {
	return detailRoutes("race_slug", h.service.GetRace, (*ancestry.Parent).RaceDetail)
}

func (h *Handler) SpeciesRoutes() chi.Router {
	return detailRoutes("species_slug", h.service.GetSpecies, func(p *ancestry.Parent) any { return p })
}

func detailRoutes(param string, get func(context.Context, string) (*ancestry.Parent, error), project func(*ancestry.Parent) any) chi.Router {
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
		shared.WriteJSON(w, http.StatusOK, project(detail))
	})
	return r
}

package inbound

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type ClassesService interface {
	ListClasses(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error)
	GetClassDetail(ctx context.Context, id string) (*classes.Class, error)
	ListSubclasses(ctx context.Context, classID string, filter shared.ListFilter) ([]classes.Subclass, int, error)
	GetSubclass(ctx context.Context, classID, subclassID string) (*classes.Subclass, error)
}

type Handler struct {
	service ClassesService
}

func NewHandler(service ClassesService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.ListClasses)
	r.Get("/{class_slug}", h.GetClass)
	r.Get("/{class_slug}/subclasses", h.ListSubclasses)
	r.Get("/{class_slug}/subclasses/{subclass_slug}", h.GetSubclass)

	return r
}

func (h *Handler) ListClasses(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if query.Has("$offset") {
		shared.WriteError(w, shared.NewBadRequestError("$offset is not supported; use $after", nil))
		return
	}
	listFilter, err := shared.NewListFilterFromRequest(r)
	if err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}
	filter := classes.ClassesListFilter{ListFilter: listFilter}
	if query.Has("$after") {
		cursor, err := platformhttp.DecodeCursor(query.Get("$after"))
		if err != nil {
			shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
			return
		}
		filter.After = &classes.ClassesPosition{Name: cursor.Name, ID: cursor.ID}
	}

	classes, hasMore, err := h.service.ListClasses(r.Context(), filter)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	items := make([]classListItemResponse, 0, len(classes))
	for _, class := range classes {
		items = append(items, classListItemResponse{
			Slug: class.Slug, Name: class.Name, HitDie: class.HitDie, ClassFields: class.ClassFields,
		})
	}
	response := classListResponse{Items: items}
	if hasMore {
		last := classes[len(classes)-1]
		response.NextCursor = (platformhttp.Cursor{Name: last.Name, ID: last.Slug}).Encode()
	}
	shared.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) GetClass(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "class_slug")
	if err := shared.ValidateID("class_slug", id); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	class, err := h.service.GetClassDetail(r.Context(), id)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, classDetail(*class))
}

func (h *Handler) ListSubclasses(w http.ResponseWriter, r *http.Request) {
	classID := chi.URLParam(r, "class_slug")
	if err := shared.ValidateID("class_slug", classID); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	filter, err := shared.NewListFilterFromRequest(r)
	if err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	subclasses, total, err := h.service.ListSubclasses(r.Context(), classID, filter)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	items := make([]subclassDetailResponse, 0, len(subclasses))
	for _, subclass := range subclasses {
		items = append(items, subclassResponse(subclass))
	}
	shared.WriteJSON(w, http.StatusOK, ListSubclassesResponse{
		Page: filter.Page(), NumberOfItems: total, Subclasses: items,
	})
}

func (h *Handler) GetSubclass(w http.ResponseWriter, r *http.Request) {
	classID := chi.URLParam(r, "class_slug")
	if err := shared.ValidateID("class_slug", classID); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	subclassID := chi.URLParam(r, "subclass_slug")
	if err := shared.ValidateID("subclass_slug", subclassID); err != nil {
		shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
		return
	}

	subclass, err := h.service.GetSubclass(r.Context(), classID, subclassID)
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, subclassDetail(*subclass))
}

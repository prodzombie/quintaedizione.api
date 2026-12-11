package inbound

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/prodzombie/quintaedizione.api/internal/search"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type HTTPHandler struct {
	service SearchService
}

func NewHTTPHandler(service SearchService) *HTTPHandler {
	return &HTTPHandler{service: service}
}

func (h *HTTPHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.search)
	return r
}

func (h *HTTPHandler) search(w http.ResponseWriter, r *http.Request) {
	results, err := h.service.Find(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		shared.WriteError(w, shared.NewInternalError(err))
		return
	}
	items := make([]httpSearchResult, 0, len(results))
	for _, result := range results {
		items = append(items, httpSearchResult{
			ResourceType: result.Type,
			Slug:         result.ID,
			ClassSlug:    result.ClassSlug,
			Name:         result.Name,
			Excerpt:      result.Excerpt,
		})
	}
	shared.WriteJSON(w, http.StatusOK, struct {
		Items []httpSearchResult `json:"items"`
	}{Items: items})
}

type httpSearchResult struct {
	ResourceType string           `json:"resource_type"`
	Slug         string           `json:"slug"`
	ClassSlug    string           `json:"class_slug,omitempty"`
	Name         string           `json:"name"`
	Excerpt      []search.Segment `json:"excerpt,omitempty"`
}

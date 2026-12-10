package app

import (
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

func listSummaries(collection *mongo.Collection, edition string, parse platformmongo.ListPredicate) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := platformhttp.ParseCursorListFilter(r)
		if err != nil {
			shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
			return
		}
		var predicate bson.D
		if parse != nil {
			predicate, err = parse(r.URL.Query())
			if err != nil {
				shared.WriteError(w, shared.NewBadRequestError(err.Error(), err))
				return
			}
		}
		items, more, err := platformmongo.ListSummaries(r.Context(), collection, edition, filter, predicate)
		if err != nil {
			shared.WriteError(w, shared.NewInternalError(err))
			return
		}
		page := platformhttp.Page[platformmongo.Summary]{Items: items}
		if more {
			last := items[len(items)-1]
			page.NextCursor = (platformhttp.Cursor{Name: last.Name, ID: last.Slug}).EncodeForRequest(r.Context())
		}
		shared.WriteJSON(w, http.StatusOK, page)
	}
}

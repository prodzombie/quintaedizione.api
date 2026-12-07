//go:build e2e

package proficiencies_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := proficiencies.NewService(repo)
	r := chi.NewRouter()
	r.Mount("/v1/proficiencies", inbound.NewHandler(service).Routes())
	return r
}

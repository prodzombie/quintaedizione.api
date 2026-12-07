//go:build e2e

package ancestry_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := ancestry.NewService(repo, edition)
	handler := inbound.NewHandler(service)
	r := chi.NewRouter()
	r.Mount("/v1/races", handler.RaceRoutes())
	r.Mount("/v1/species", handler.SpeciesRoutes())
	return r
}

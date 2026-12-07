//go:build e2e

package spells_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := spells.NewService(repo, nil)
	router := chi.NewRouter()
	router.Mount("/v1/spells", inbound.NewHandler(service).Routes())
	return router
}

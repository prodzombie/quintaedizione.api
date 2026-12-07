//go:build e2e

package monsters_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	"github.com/prodzombie/quintaedizione.api/internal/monsters/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/monsters/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := monsters.NewService(repo, nil)
	router := chi.NewRouter()
	router.Mount("/v1/monsters", inbound.NewHandler(service).Routes())
	return router
}

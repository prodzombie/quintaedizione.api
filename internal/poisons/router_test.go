//go:build e2e

package poisons_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/poisons"
	"github.com/prodzombie/quintaedizione.api/internal/poisons/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/poisons/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := poisons.NewService(repo, nil)
	router := chi.NewRouter()
	router.Mount("/v1/poisons", inbound.NewHandler(service).Routes())
	return router
}

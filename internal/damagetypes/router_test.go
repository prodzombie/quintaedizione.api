//go:build e2e

package damagetypes_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := damagetypes.NewService(repo)
	router := chi.NewRouter()
	router.Mount("/v1/damage-types", inbound.NewHandler(service).Routes())
	return router
}

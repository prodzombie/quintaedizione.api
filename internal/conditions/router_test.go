//go:build e2e

package conditions_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/conditions"
	"github.com/prodzombie/quintaedizione.api/internal/conditions/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/conditions/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := conditions.NewService(repo)
	router := chi.NewRouter()
	router.Mount("/v1/conditions", inbound.NewHandler(service).Routes())
	return router
}

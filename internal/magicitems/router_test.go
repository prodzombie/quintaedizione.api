//go:build e2e

package magicitems_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := magicitems.NewService(repo, nil)
	router := chi.NewRouter()
	router.Mount("/v1/magic-items", inbound.NewHandler(service).Routes())
	return router
}

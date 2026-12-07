//go:build e2e

package alignments_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	"github.com/prodzombie/quintaedizione.api/internal/alignments/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/alignments/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := alignments.NewService(repo)
	router := chi.NewRouter()
	router.Mount("/v1/alignments", inbound.NewHandler(service).Routes())
	return router
}

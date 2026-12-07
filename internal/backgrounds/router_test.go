//go:build e2e

package backgrounds_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := backgrounds.NewService(repo)
	r := chi.NewRouter()
	r.Mount("/v1/backgrounds", inbound.NewHandler(service).Routes())
	return r
}

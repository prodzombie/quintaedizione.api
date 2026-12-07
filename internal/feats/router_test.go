//go:build e2e

package feats_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/feats"
	"github.com/prodzombie/quintaedizione.api/internal/feats/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/feats/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := feats.NewService(repo)
	r := chi.NewRouter()
	r.Mount("/v1/feats", inbound.NewHandler(service).Routes())
	return r
}

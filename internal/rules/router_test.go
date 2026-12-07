//go:build e2e

package rules_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/rules"
	"github.com/prodzombie/quintaedizione.api/internal/rules/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/rules/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := rules.NewService(repo)
	router := chi.NewRouter()
	router.Mount("/v1/rules", inbound.NewHandler(service).Routes())
	return router
}

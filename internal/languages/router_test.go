//go:build e2e

package languages_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/languages"
	"github.com/prodzombie/quintaedizione.api/internal/languages/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/languages/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := languages.NewService(repo)
	router := chi.NewRouter()
	router.Mount("/v1/languages", inbound.NewHandler(service).Routes())
	return router
}

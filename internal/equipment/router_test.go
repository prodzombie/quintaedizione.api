//go:build e2e

package equipment_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	"github.com/prodzombie/quintaedizione.api/internal/equipment/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/equipment/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := equipment.NewService(repo, nil)
	router := chi.NewRouter()
	router.Mount("/v1/equipment", inbound.NewHandler(service).Routes())
	return router
}

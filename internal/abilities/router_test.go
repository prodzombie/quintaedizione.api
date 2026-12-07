//go:build e2e

package abilities_test

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	"github.com/prodzombie/quintaedizione.api/internal/abilities/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/abilities/outbound"
)

func newSliceRouter(db *mongo.Database, edition string) http.Handler {
	repo := outbound.NewMongoRepository(db, edition)
	service := abilities.NewService(repo)
	r := chi.NewRouter()
	handler := inbound.NewHandler(service)
	r.Mount("/v1/ability-scores", handler.AbilityScoreRoutes())
	r.Mount("/v1/skills", handler.SkillRoutes())
	return r
}

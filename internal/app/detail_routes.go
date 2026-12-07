package app

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/spells"
	spellsin "github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
)

func mountCatalogRoutes(r chi.Router, db *mongo.Database, edition string, logger *slog.Logger) {
	mount := func(collection string, routes chi.Router, predicate platformmongo.ListPredicate) {
		routes.Get("/", listSummaries(db.Collection(collection), edition, predicate))
		r.Mount("/"+collection, routes)
	}

	spellsRepo := spellsout.NewMongoRepository(db, edition)
	spellsHandler := spellsin.NewHandler(spells.NewService(spellsRepo, logger))
	mount("spells", spellsHandler.Routes(), spellsout.ListPredicate)

}

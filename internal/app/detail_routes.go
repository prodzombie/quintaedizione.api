package app

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	damagetypesin "github.com/prodzombie/quintaedizione.api/internal/damagetypes/inbound"
	damagetypesout "github.com/prodzombie/quintaedizione.api/internal/damagetypes/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/conditions"
	conditionsin "github.com/prodzombie/quintaedizione.api/internal/conditions/inbound"
	conditionsout "github.com/prodzombie/quintaedizione.api/internal/conditions/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	alignmentsin "github.com/prodzombie/quintaedizione.api/internal/alignments/inbound"
	alignmentsout "github.com/prodzombie/quintaedizione.api/internal/alignments/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/languages"
	languagesin "github.com/prodzombie/quintaedizione.api/internal/languages/inbound"
	languagesout "github.com/prodzombie/quintaedizione.api/internal/languages/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/rules"
	rulesin "github.com/prodzombie/quintaedizione.api/internal/rules/inbound"
	rulesout "github.com/prodzombie/quintaedizione.api/internal/rules/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	monstersin "github.com/prodzombie/quintaedizione.api/internal/monsters/inbound"
	monstersout "github.com/prodzombie/quintaedizione.api/internal/monsters/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/spells"
	spellsin "github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/poisons"
	poisonsin "github.com/prodzombie/quintaedizione.api/internal/poisons/inbound"
	poisonsout "github.com/prodzombie/quintaedizione.api/internal/poisons/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	magicitemsin "github.com/prodzombie/quintaedizione.api/internal/magicitems/inbound"
	magicitemsout "github.com/prodzombie/quintaedizione.api/internal/magicitems/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	equipmentin "github.com/prodzombie/quintaedizione.api/internal/equipment/inbound"
	equipmentout "github.com/prodzombie/quintaedizione.api/internal/equipment/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	proficienciesin "github.com/prodzombie/quintaedizione.api/internal/proficiencies/inbound"
	proficienciesout "github.com/prodzombie/quintaedizione.api/internal/proficiencies/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	abilitiesin "github.com/prodzombie/quintaedizione.api/internal/abilities/inbound"
	abilitiesout "github.com/prodzombie/quintaedizione.api/internal/abilities/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/feats"
	featsin "github.com/prodzombie/quintaedizione.api/internal/feats/inbound"
	featsout "github.com/prodzombie/quintaedizione.api/internal/feats/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	ancestryin "github.com/prodzombie/quintaedizione.api/internal/ancestry/inbound"
	ancestryout "github.com/prodzombie/quintaedizione.api/internal/ancestry/outbound"

	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	backgroundsin "github.com/prodzombie/quintaedizione.api/internal/backgrounds/inbound"
	backgroundsout "github.com/prodzombie/quintaedizione.api/internal/backgrounds/outbound"
)

func mountCatalogRoutes(r chi.Router, db *mongo.Database, edition string, logger *slog.Logger) {
	mount := func(collection string, routes chi.Router, predicate platformmongo.ListPredicate) {
		routes.Get("/", listSummaries(db.Collection(collection), edition, predicate))
		r.Mount("/"+collection, routes)
	}

	damagetypesRepo := damagetypesout.NewMongoRepository(db, edition)
	damagetypesHandler := damagetypesin.NewHandler(damagetypes.NewService(damagetypesRepo))
	mount("damage-types", damagetypesHandler.Routes(), nil)

	conditionsRepo := conditionsout.NewMongoRepository(db, edition)
	conditionsHandler := conditionsin.NewHandler(conditions.NewService(conditionsRepo))
	mount("conditions", conditionsHandler.Routes(), nil)

	alignmentsRepo := alignmentsout.NewMongoRepository(db, edition)
	alignmentsHandler := alignmentsin.NewHandler(alignments.NewService(alignmentsRepo))
	mount("alignments", alignmentsHandler.Routes(), nil)

	languagesRepo := languagesout.NewMongoRepository(db, edition)
	languagesHandler := languagesin.NewHandler(languages.NewService(languagesRepo))
	mount("languages", languagesHandler.Routes(), languagesout.ListPredicate)

	rulesRepo := rulesout.NewMongoRepository(db, edition)
	rulesHandler := rulesin.NewHandler(rules.NewService(rulesRepo))
	mount("rules", rulesHandler.Routes(), rulesout.ListPredicate)

	monstersRepo := monstersout.NewMongoRepository(db, edition)
	monstersHandler := monstersin.NewHandler(monsters.NewService(monstersRepo, logger))
	mount("monsters", monstersHandler.Routes(), monstersout.ListPredicate)

	spellsRepo := spellsout.NewMongoRepository(db, edition)
	spellsHandler := spellsin.NewHandler(spells.NewService(spellsRepo, logger))
	mount("spells", spellsHandler.Routes(), spellsout.ListPredicate)

	poisonsRepo := poisonsout.NewMongoRepository(db, edition)
	poisonsHandler := poisonsin.NewHandler(poisons.NewService(poisonsRepo, logger))
	mount("poisons", poisonsHandler.Routes(), poisonsout.ListPredicate)

	magicitemsRepo := magicitemsout.NewMongoRepository(db, edition)
	magicitemsHandler := magicitemsin.NewHandler(magicitems.NewService(magicitemsRepo, logger))
	mount("magic-items", magicitemsHandler.Routes(), magicitemsout.ListPredicate)

	equipmentRepo := equipmentout.NewMongoRepository(db, edition)
	equipmentHandler := equipmentin.NewHandler(equipment.NewService(equipmentRepo, logger))
	mount("equipment", equipmentHandler.Routes(), equipmentout.ListPredicate)

	proficienciesRepo := proficienciesout.NewMongoRepository(db, edition)
	proficienciesHandler := proficienciesin.NewHandler(proficiencies.NewService(proficienciesRepo))
	mount("proficiencies", proficienciesHandler.Routes(), proficienciesout.ListPredicate)

	abilitiesRepo := abilitiesout.NewMongoRepository(db, edition)
	abilitiesHandler := abilitiesin.NewHandler(abilities.NewService(abilitiesRepo))
	mount("ability-scores", abilitiesHandler.AbilityScoreRoutes(), nil)
	mount("skills", abilitiesHandler.SkillRoutes(), abilitiesout.SkillListPredicate)

	featsRepo := featsout.NewMongoRepository(db, edition)
	featsHandler := featsin.NewHandler(feats.NewService(featsRepo))
	mount("feats", featsHandler.Routes(), featsout.ListPredicate)

	ancestryRepo := ancestryout.NewMongoRepository(db, edition)
	ancestryHandler := ancestryin.NewHandler(ancestry.NewService(ancestryRepo, edition))
	mount("races", ancestryHandler.RaceRoutes(), ancestryout.ListPredicate)
	mount("species", ancestryHandler.SpeciesRoutes(), ancestryout.ListPredicate)

	backgroundsRepo := backgroundsout.NewMongoRepository(db, edition)
	backgroundsHandler := backgroundsin.NewHandler(backgrounds.NewService(backgroundsRepo))
	mount("backgrounds", backgroundsHandler.Routes(), backgroundsout.ListPredicate)

}

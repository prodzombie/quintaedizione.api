package app

import (
	"github.com/go-chi/chi/v5"
	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	damagetypesin "github.com/prodzombie/quintaedizione.api/internal/damagetypes/inbound"

	conditionsin "github.com/prodzombie/quintaedizione.api/internal/conditions/inbound"

	alignmentsin "github.com/prodzombie/quintaedizione.api/internal/alignments/inbound"

	languagesin "github.com/prodzombie/quintaedizione.api/internal/languages/inbound"
	languagesout "github.com/prodzombie/quintaedizione.api/internal/languages/outbound"

	rulesin "github.com/prodzombie/quintaedizione.api/internal/rules/inbound"
	rulesout "github.com/prodzombie/quintaedizione.api/internal/rules/outbound"

	monstersin "github.com/prodzombie/quintaedizione.api/internal/monsters/inbound"
	monstersout "github.com/prodzombie/quintaedizione.api/internal/monsters/outbound"

	spellsin "github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"

	poisonsin "github.com/prodzombie/quintaedizione.api/internal/poisons/inbound"
	poisonsout "github.com/prodzombie/quintaedizione.api/internal/poisons/outbound"

	magicitemsin "github.com/prodzombie/quintaedizione.api/internal/magicitems/inbound"
	magicitemsout "github.com/prodzombie/quintaedizione.api/internal/magicitems/outbound"

	equipmentin "github.com/prodzombie/quintaedizione.api/internal/equipment/inbound"
	equipmentout "github.com/prodzombie/quintaedizione.api/internal/equipment/outbound"

	proficienciesin "github.com/prodzombie/quintaedizione.api/internal/proficiencies/inbound"
	proficienciesout "github.com/prodzombie/quintaedizione.api/internal/proficiencies/outbound"

	abilitiesin "github.com/prodzombie/quintaedizione.api/internal/abilities/inbound"
	abilitiesout "github.com/prodzombie/quintaedizione.api/internal/abilities/outbound"

	featsin "github.com/prodzombie/quintaedizione.api/internal/feats/inbound"
	featsout "github.com/prodzombie/quintaedizione.api/internal/feats/outbound"

	ancestryin "github.com/prodzombie/quintaedizione.api/internal/ancestry/inbound"
	ancestryout "github.com/prodzombie/quintaedizione.api/internal/ancestry/outbound"

	backgroundsin "github.com/prodzombie/quintaedizione.api/internal/backgrounds/inbound"
	backgroundsout "github.com/prodzombie/quintaedizione.api/internal/backgrounds/outbound"
)

func (a *App) mountCatalogRoutes(r chi.Router, db *mongo.Database, edition string) {
	mount := func(collection string, routes chi.Router, predicate platformmongo.ListPredicate) {
		routes.Get("/", listSummaries(db.Collection(collection), edition, predicate))
		r.With(platformhttp.CatalogLanguage).Mount("/"+collection, routes)
	}

	damagetypesHandler := damagetypesin.NewHandler(a.deps.DamageTypesService)
	mount("damage-types", damagetypesHandler.Routes(), nil)

	conditionsHandler := conditionsin.NewHandler(a.deps.ConditionsService)
	mount("conditions", conditionsHandler.Routes(), nil)

	alignmentsHandler := alignmentsin.NewHandler(a.deps.AlignmentsService)
	mount("alignments", alignmentsHandler.Routes(), nil)

	languagesHandler := languagesin.NewHandler(a.deps.LanguagesService)
	mount("languages", languagesHandler.Routes(), languagesout.ListPredicate)

	rulesHandler := rulesin.NewHandler(a.deps.RulesService)
	mount("rules", rulesHandler.Routes(), rulesout.ListPredicate)

	monstersHandler := monstersin.NewHandler(a.deps.MonstersService)
	mount("monsters", monstersHandler.Routes(), monstersout.ListPredicate)

	spellsHandler := spellsin.NewHandler(a.deps.SpellsService)
	mount("spells", spellsHandler.Routes(), spellsout.ListPredicate)

	poisonsHandler := poisonsin.NewHandler(a.deps.PoisonsService)
	mount("poisons", poisonsHandler.Routes(), poisonsout.ListPredicate)

	magicitemsHandler := magicitemsin.NewHandler(a.deps.MagicItemsService)
	mount("magic-items", magicitemsHandler.Routes(), magicitemsout.ListPredicate)

	equipmentHandler := equipmentin.NewHandler(a.deps.EquipmentService)
	mount("equipment", equipmentHandler.Routes(), equipmentout.ListPredicate)
	r.With(platformhttp.CatalogLanguage).Get("/equipment-categories/{category_slug}", equipmentin.CategoryDetail(a.deps.EquipmentCategories))

	proficienciesHandler := proficienciesin.NewHandler(a.deps.ProficienciesService)
	mount("proficiencies", proficienciesHandler.Routes(), proficienciesout.ListPredicate)

	abilitiesHandler := abilitiesin.NewHandler(a.deps.AbilitiesService)
	mount("ability-scores", abilitiesHandler.AbilityScoreRoutes(), nil)
	mount("skills", abilitiesHandler.SkillRoutes(), abilitiesout.SkillListPredicate)

	featsHandler := featsin.NewHandler(a.deps.FeatsService)
	mount("feats", featsHandler.Routes(), featsout.ListPredicate)

	ancestryHandler := ancestryin.NewHandler(a.deps.AncestryService)
	mount("races", ancestryHandler.RaceRoutes(), ancestryout.ListPredicate)
	mount("species", ancestryHandler.SpeciesRoutes(), ancestryout.ListPredicate)

	backgroundsHandler := backgroundsin.NewHandler(a.deps.BackgroundsService)
	mount("backgrounds", backgroundsHandler.Routes(), backgroundsout.ListPredicate)

}

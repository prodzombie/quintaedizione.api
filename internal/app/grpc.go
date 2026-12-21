package app

import (
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"

	abilitiesv1 "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	alignmentsv1 "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	ancestryv1 "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	backgroundsv1 "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	catalogv2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	classesv1 "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	magicitemsv1 "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	monstersv1 "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	poisonsv1 "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	proficienciesv1 "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	rulesv1 "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	spellsv1 "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	abilitiesin "github.com/prodzombie/quintaedizione.api/internal/abilities/inbound"
	alignmentsin "github.com/prodzombie/quintaedizione.api/internal/alignments/inbound"
	ancestryin "github.com/prodzombie/quintaedizione.api/internal/ancestry/inbound"
	backgroundsin "github.com/prodzombie/quintaedizione.api/internal/backgrounds/inbound"
	classesin "github.com/prodzombie/quintaedizione.api/internal/classes/inbound"
	conditionsin "github.com/prodzombie/quintaedizione.api/internal/conditions/inbound"
	damagetypesin "github.com/prodzombie/quintaedizione.api/internal/damagetypes/inbound"
	equipmentin "github.com/prodzombie/quintaedizione.api/internal/equipment/inbound"
	featsin "github.com/prodzombie/quintaedizione.api/internal/feats/inbound"
	languagesin "github.com/prodzombie/quintaedizione.api/internal/languages/inbound"
	magicitemsin "github.com/prodzombie/quintaedizione.api/internal/magicitems/inbound"
	monstersin "github.com/prodzombie/quintaedizione.api/internal/monsters/inbound"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	poisonsin "github.com/prodzombie/quintaedizione.api/internal/poisons/inbound"
	proficienciesin "github.com/prodzombie/quintaedizione.api/internal/proficiencies/inbound"
	rulesin "github.com/prodzombie/quintaedizione.api/internal/rules/inbound"
	searchin "github.com/prodzombie/quintaedizione.api/internal/search/inbound"
	spellsin "github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
)

func (a *App) NewGRPCServer() *platformgrpc.Server {
	server := platformgrpc.NewServer(a.deps.Config.APIKey)
	abilitiesv1.RegisterAbilitiesServiceServer(server, abilitiesin.NewGRPCHandler(a.deps.AbilitiesService, a.catalogList("ability-scores", nil), a.catalogList("skills", nil)))
	alignmentsv1.RegisterAlignmentsServiceServer(server, alignmentsin.NewGRPCHandler(a.deps.AlignmentsService, a.catalogList("alignments", nil)))
	ancestryv1.RegisterAncestryServiceServer(server, ancestryin.NewGRPCHandler(a.deps.AncestryService, a.catalogList("species", nil), a.catalogList("races", nil)))
	backgroundsv1.RegisterBackgroundsServiceServer(server, backgroundsin.NewGRPCHandler(a.deps.BackgroundsService, a.catalogList("backgrounds", nil)))
	classesv1.RegisterClassesServiceServer(server, classesin.NewGRPCHandler(a.deps.ClassesService, a.catalogList("classes", nil), a.catalogList("subclasses", subclassScope)))
	conditionsv1.RegisterConditionsServiceServer(server, conditionsin.NewGRPCHandler(a.deps.ConditionsService, a.catalogList("conditions", nil)))
	damagetypesv1.RegisterDamageTypesServiceServer(server, damagetypesin.NewGRPCHandler(a.deps.DamageTypesService, a.catalogList("damage-types", nil)))
	equipmentHandler := equipmentin.NewGRPCHandler(a.deps.EquipmentService, a.catalogList("equipment", nil))
	equipmentHandler.Categories = a.deps.EquipmentCategories
	equipmentv1.RegisterEquipmentServiceServer(server, equipmentHandler)
	featsv1.RegisterFeatsServiceServer(server, featsin.NewGRPCHandler(a.deps.FeatsService, a.catalogList("feats", nil)))
	languagesv1.RegisterLanguagesServiceServer(server, languagesin.NewGRPCHandler(a.deps.LanguagesService, a.catalogList("languages", nil)))
	magicitemsv1.RegisterMagicItemsServiceServer(server, magicitemsin.NewGRPCHandler(a.deps.MagicItemsService, a.catalogList("magic-items", nil)))
	monstersv1.RegisterMonstersServiceServer(server, monstersin.NewGRPCHandler(a.deps.MonstersService, a.catalogList("monsters", nil)))
	poisonsv1.RegisterPoisonsServiceServer(server, poisonsin.NewGRPCHandler(a.deps.PoisonsService, a.catalogList("poisons", nil)))
	proficienciesv1.RegisterProficienciesServiceServer(server, proficienciesin.NewGRPCHandler(a.deps.ProficienciesService, a.catalogList("proficiencies", nil)))
	rulesv1.RegisterRulesServiceServer(server, rulesin.NewGRPCHandler(a.deps.RulesService, a.catalogList("rules", nil)))
	spellsv1.RegisterSpellsServiceServer(server, spellsin.NewGRPCHandler(a.deps.SpellsService, a.catalogList("spells", spellsout.ListPredicate)))
	searchv1.RegisterSearchServiceServer(server, searchin.NewGRPCHandler(a.deps.SearchService))
	catalogv2.RegisterCatalogServiceServer(server, a.catalogV2)
	return server
}

func subclassScope(args url.Values) (bson.D, error) {
	return platformmongo.MatchText(args, "class_slug", "data.class.slug"), nil
}

func (a *App) catalogList(name string, predicate platformmongo.ListPredicate) platformgrpc.PageReader {
	cfg := a.deps.Config.Database
	collection := a.client.Database(cfg.Name).Collection(name)
	return catalogPageReader(collection, cfg.Edition, predicate)
}

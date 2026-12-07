package app

import (
	"context"

	abilitiesv1 "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	alignmentsv1 "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	ancestryv1 "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	backgroundsv1 "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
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
	spellsin "github.com/prodzombie/quintaedizione.api/internal/spells/inbound"
)

func (a *App) NewGRPCServer() *platformgrpc.Server {
	server := platformgrpc.NewServer(a.deps.Config.APIKey)
	abilitiesv1.RegisterAbilitiesServiceServer(server, abilitiesin.NewGRPCHandler(a.deps.AbilitiesService, a.catalogList("ability-scores"), a.catalogList("skills")))
	alignmentsv1.RegisterAlignmentsServiceServer(server, alignmentsin.NewGRPCHandler(a.deps.AlignmentsService, a.catalogList("alignments")))
	ancestryv1.RegisterAncestryServiceServer(server, ancestryin.NewGRPCHandler(a.deps.AncestryService, a.catalogList("species"), a.catalogList("races")))
	backgroundsv1.RegisterBackgroundsServiceServer(server, backgroundsin.NewGRPCHandler(a.deps.BackgroundsService, a.catalogList("backgrounds")))
	classesv1.RegisterClassesServiceServer(server, classesin.NewGRPCHandler(a.deps.ClassesService))
	conditionsv1.RegisterConditionsServiceServer(server, conditionsin.NewGRPCHandler(a.deps.ConditionsService, a.catalogList("conditions")))
	damagetypesv1.RegisterDamageTypesServiceServer(server, damagetypesin.NewGRPCHandler(a.deps.DamageTypesService, a.catalogList("damage-types")))
	equipmentv1.RegisterEquipmentServiceServer(server, equipmentin.NewGRPCHandler(a.deps.EquipmentService, a.catalogList("equipment")))
	featsv1.RegisterFeatsServiceServer(server, featsin.NewGRPCHandler(a.deps.FeatsService, a.catalogList("feats")))
	languagesv1.RegisterLanguagesServiceServer(server, languagesin.NewGRPCHandler(a.deps.LanguagesService, a.catalogList("languages")))
	magicitemsv1.RegisterMagicItemsServiceServer(server, magicitemsin.NewGRPCHandler(a.deps.MagicItemsService, a.catalogList("magic-items")))
	monstersv1.RegisterMonstersServiceServer(server, monstersin.NewGRPCHandler(a.deps.MonstersService, a.catalogList("monsters")))
	poisonsv1.RegisterPoisonsServiceServer(server, poisonsin.NewGRPCHandler(a.deps.PoisonsService, a.catalogList("poisons")))
	proficienciesv1.RegisterProficienciesServiceServer(server, proficienciesin.NewGRPCHandler(a.deps.ProficienciesService, a.catalogList("proficiencies")))
	rulesv1.RegisterRulesServiceServer(server, rulesin.NewGRPCHandler(a.deps.RulesService, a.catalogList("rules")))
	spellsv1.RegisterSpellsServiceServer(server, spellsin.NewGRPCHandler(a.deps.SpellsService, a.catalogList("spells")))
	return server
}

func (a *App) catalogList(name string) func(context.Context) ([]platformmongo.Summary, error) {
	cfg := a.deps.Config.Database
	collection := a.client.Database(cfg.Name).Collection(name)
	return func(ctx context.Context) ([]platformmongo.Summary, error) {
		return platformmongo.ListAllSummaries(ctx, collection, cfg.Edition)
	}
}

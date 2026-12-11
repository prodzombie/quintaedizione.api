package app

import (
	"context"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	abilitiesout "github.com/prodzombie/quintaedizione.api/internal/abilities/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	alignmentsout "github.com/prodzombie/quintaedizione.api/internal/alignments/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	ancestryout "github.com/prodzombie/quintaedizione.api/internal/ancestry/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	backgroundsout "github.com/prodzombie/quintaedizione.api/internal/backgrounds/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	classesout "github.com/prodzombie/quintaedizione.api/internal/classes/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
	conditionsout "github.com/prodzombie/quintaedizione.api/internal/conditions/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	damagetypesout "github.com/prodzombie/quintaedizione.api/internal/damagetypes/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	equipmentout "github.com/prodzombie/quintaedizione.api/internal/equipment/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/feats"
	featsout "github.com/prodzombie/quintaedizione.api/internal/feats/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/languages"
	languagesout "github.com/prodzombie/quintaedizione.api/internal/languages/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	magicitemsout "github.com/prodzombie/quintaedizione.api/internal/magicitems/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	monstersout "github.com/prodzombie/quintaedizione.api/internal/monsters/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/poisons"
	poisonsout "github.com/prodzombie/quintaedizione.api/internal/poisons/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	proficienciesout "github.com/prodzombie/quintaedizione.api/internal/proficiencies/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/rules"
	rulesout "github.com/prodzombie/quintaedizione.api/internal/rules/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/search"
	searchout "github.com/prodzombie/quintaedizione.api/internal/search/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
)

type Dependencies struct {
	AbilitiesService     *abilities.Service
	AlignmentsService    *alignments.Service
	AncestryService      *ancestry.Service
	BackgroundsService   *backgrounds.Service
	ConditionsService    *conditions.Service
	DamageTypesService   *damagetypes.Service
	EquipmentService     *equipment.Service
	EquipmentCategories  equipment.CategoryReader
	FeatsService         *feats.Service
	LanguagesService     *languages.Service
	MagicItemsService    *magicitems.Service
	MonstersService      *monsters.Service
	PoisonsService       *poisons.Service
	ProficienciesService *proficiencies.Service
	RulesService         *rules.Service
	SpellsService        *spells.Service
	ClassesService       *classes.Service
	SearchService        *search.Service
	Ping                 func(context.Context) error
	Logger               *slog.Logger
	Config               *config.Config
}

func newDependencies(client *mongo.Client, cfg *config.Config, logger *slog.Logger) *Dependencies {
	db := client.Database(cfg.Database.Name)
	equipmentRepo := equipmentout.NewMongoRepository(db, cfg.Database.Edition)
	return &Dependencies{
		ClassesService:       classes.NewService(classesout.NewMongoRepository(db, cfg.Database.Edition), logger),
		SearchService:        search.NewService(cfg.Database.Edition, searchout.NewMongoRepository(db)),
		AbilitiesService:     abilities.NewService(abilitiesout.NewMongoRepository(db, cfg.Database.Edition)),
		AlignmentsService:    alignments.NewService(alignmentsout.NewMongoRepository(db, cfg.Database.Edition)),
		AncestryService:      ancestry.NewService(ancestryout.NewMongoRepository(db, cfg.Database.Edition), cfg.Database.Edition),
		BackgroundsService:   backgrounds.NewService(backgroundsout.NewMongoRepository(db, cfg.Database.Edition)),
		ConditionsService:    conditions.NewService(conditionsout.NewMongoRepository(db, cfg.Database.Edition)),
		DamageTypesService:   damagetypes.NewService(damagetypesout.NewMongoRepository(db, cfg.Database.Edition)),
		EquipmentService:     equipment.NewService(equipmentRepo, logger),
		EquipmentCategories:  equipmentRepo,
		FeatsService:         feats.NewService(featsout.NewMongoRepository(db, cfg.Database.Edition)),
		LanguagesService:     languages.NewService(languagesout.NewMongoRepository(db, cfg.Database.Edition)),
		MagicItemsService:    magicitems.NewService(magicitemsout.NewMongoRepository(db, cfg.Database.Edition), logger),
		MonstersService:      monsters.NewService(monstersout.NewMongoRepository(db, cfg.Database.Edition), logger),
		PoisonsService:       poisons.NewService(poisonsout.NewMongoRepository(db, cfg.Database.Edition), logger),
		ProficienciesService: proficiencies.NewService(proficienciesout.NewMongoRepository(db, cfg.Database.Edition)),
		RulesService:         rules.NewService(rulesout.NewMongoRepository(db, cfg.Database.Edition)),
		SpellsService:        spells.NewService(spellsout.NewMongoRepository(db, cfg.Database.Edition), logger),
		Ping:                 func(ctx context.Context) error { return client.Ping(ctx, nil) },
		Config:               cfg,
		Logger:               logger,
	}
}

package app

import (
	"context"
	"encoding/json"
	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	magicitemsout "github.com/prodzombie/quintaedizione.api/internal/magicitems/outbound"
	monstersout "github.com/prodzombie/quintaedizione.api/internal/monsters/outbound"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"path"
	"strings"

	abilitiesv1 "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	alignmentsv1 "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	ancestryv1 "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	backgroundsv1 "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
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
	poisonsin "github.com/prodzombie/quintaedizione.api/internal/poisons/inbound"
	proficienciesin "github.com/prodzombie/quintaedizione.api/internal/proficiencies/inbound"
	rulesin "github.com/prodzombie/quintaedizione.api/internal/rules/inbound"
)

func (a *App) catalogV2Detail(ctx context.Context, r *pb.CatalogResource) error {
	slug := r.GetReference().GetSlug()
	switch r.GetReference().GetKind() {
	case "ability-scores":
		result, err := abilitiesin.NewGRPCHandler(a.deps.AbilitiesService, nil, nil).GetAbilityScore(ctx, &abilitiesv1.GetAbilityScoreRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_AbilityScore{AbilityScore: result.GetAbilityScore()}
	case "skills":
		result, err := abilitiesin.NewGRPCHandler(a.deps.AbilitiesService, nil, nil).GetSkill(ctx, &abilitiesv1.GetSkillRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Skill{Skill: result.GetSkill()}
	case "alignments":
		result, err := alignmentsin.NewGRPCHandler(a.deps.AlignmentsService, nil).GetAlignment(ctx, &alignmentsv1.GetAlignmentRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Alignment{Alignment: result.GetAlignment()}
	case "races":
		result, err := ancestryin.NewGRPCHandler(a.deps.AncestryService, nil, nil).GetRace(ctx, &ancestryv1.GetRaceRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Race{Race: result.GetRace()}
	case "species":
		result, err := ancestryin.NewGRPCHandler(a.deps.AncestryService, nil, nil).GetSpecies(ctx, &ancestryv1.GetSpeciesRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Species{Species: result.GetSpecies()}
	case "backgrounds":
		result, err := backgroundsin.NewGRPCHandler(a.deps.BackgroundsService, nil).GetBackground(ctx, &backgroundsv1.GetBackgroundRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Background{Background: result.GetBackground()}
	case "classes":
		result, err := classesin.NewGRPCHandler(a.deps.ClassesService, nil, nil).GetClass(ctx, &classesv1.GetClassRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Class{Class: result.GetClass()}
	case "subclasses":
		result, err := classesin.NewGRPCHandler(a.deps.ClassesService, nil, nil).GetSubclass(ctx, &classesv1.GetSubclassRequest{Slug: slug, ClassSlug: r.GetData().GetFields()["class"].GetStructValue().GetFields()["slug"].GetStringValue()})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Subclass{Subclass: result.GetSubclass()}
	case "conditions":
		result, err := conditionsin.NewGRPCHandler(a.deps.ConditionsService, nil).GetCondition(ctx, &conditionsv1.GetConditionRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Condition{Condition: result.GetCondition()}
	case "damage-types":
		result, err := damagetypesin.NewGRPCHandler(a.deps.DamageTypesService, nil).GetDamageType(ctx, &damagetypesv1.GetDamageTypeRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_DamageType{DamageType: result.GetDamageType()}
	case "equipment-categories":
		handler := equipmentin.NewGRPCHandler(a.deps.EquipmentService, nil)
		handler.Categories = a.deps.EquipmentCategories
		result, err := handler.GetEquipmentCategory(ctx, &equipmentv1.GetEquipmentCategoryRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_EquipmentCategory{EquipmentCategory: result.GetCategory()}
	case "equipment":
		data := r.GetData().AsMap()
		renameV2Description(data)
		item := &equipmentv1.Equipment{}
		if err := decodeV2Detail(equipment.Equipment(data).Detail(), item); err != nil {
			return platformgrpc.ReadError(err, "equipment", slug)
		}
		r.Detail = &pb.CatalogResource_Equipment{Equipment: item}
	case "feats":
		result, err := featsin.NewGRPCHandler(a.deps.FeatsService, nil).GetFeat(ctx, &featsv1.GetFeatRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Feat{Feat: result.GetFeat()}
	case "languages":
		result, err := languagesin.NewGRPCHandler(a.deps.LanguagesService, nil).GetLanguage(ctx, &languagesv1.GetLanguageRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Language{Language: result.GetLanguage()}
	case "magic-items":
		data, err := snapshotBSON(r)
		if err != nil {
			return platformgrpc.ReadError(err, "magic item", slug)
		}
		domain, err := magicitemsout.DecodeSource(slug, data)
		if err != nil {
			return platformgrpc.ReadError(err, "magic item", slug)
		}
		result := &magicitemsv1.MagicItem{}
		if err = decodeV2Detail(domain, result); err != nil {
			return platformgrpc.ReadError(err, "magic item", slug)
		}
		r.Detail = &pb.CatalogResource_MagicItem{MagicItem: result}
	case "monsters":
		data, err := snapshotBSON(r)
		if err != nil {
			return platformgrpc.ReadError(err, "monster", slug)
		}
		domain, err := monstersout.DecodeSource(slug, data)
		if err != nil {
			return platformgrpc.ReadError(err, "monster", slug)
		}
		result := &monstersv1.Monster{}
		if err = decodeV2Detail(domain, result); err != nil {
			return platformgrpc.ReadError(err, "monster", slug)
		}
		r.Detail = &pb.CatalogResource_Monster{Monster: result}
	case "poisons":
		result, err := poisonsin.NewGRPCHandler(a.deps.PoisonsService, nil).GetPoison(ctx, &poisonsv1.GetPoisonRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Poison{Poison: result.GetPoison()}
	case "proficiencies":
		result, err := proficienciesin.NewGRPCHandler(a.deps.ProficienciesService, nil).GetProficiency(ctx, &proficienciesv1.GetProficiencyRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Proficiency{Proficiency: result.GetProficiency()}
	case "rules":
		result, err := rulesin.NewGRPCHandler(a.deps.RulesService, nil).GetRule(ctx, &rulesv1.GetRuleRequest{Slug: slug})
		if err != nil {
			return err
		}
		r.Detail = &pb.CatalogResource_Rule{Rule: result.GetRule()}
	case "spells":
		data := r.GetData().AsMap()
		renameV2Description(data)
		if dc, ok := data["dc"].(map[string]any); ok {
			renameV2Description(dc)
		}
		if saves, ok := data["additional_saving_throws"].([]any); ok {
			for _, save := range saves {
				if dc, ok := save.(map[string]any); ok {
					renameV2Description(dc)
				}
			}
		}
		spell := &spellsv1.Spell{}
		if err := decodeV2Detail(spells.Spell(data).Detail(), spell); err != nil {
			return platformgrpc.ReadError(err, "spell", slug)
		}
		r.Detail = &pb.CatalogResource_Spell{Spell: spell}
	}
	return nil
}

func renameV2Description(data map[string]any) {
	if desc, ok := data["desc"]; ok {
		data["description"] = desc
		delete(data, "desc")
	}
}

func decodeV2Detail(data any, target proto.Message) error {
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(encoded, target)
}

func snapshotBSON(r *pb.CatalogResource) (bson.M, error) {
	data := r.GetData().AsMap()
	if asset, ok := data["image_asset"].(string); ok {
		kind, name, found := strings.Cut(asset, ":")
		if found && kind == r.GetReference().GetKind() {
			data["image"] = path.Join("/api/images", kind, name+".png")
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	var document bson.M
	err = bson.UnmarshalExtJSON(raw, false, &document)
	return document, err
}
